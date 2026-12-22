package erp

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// Modules that may only be written through the posting functions, so books never drift.
var postedModules = map[string]bool{"sales": true, "grn": true, "returns": true, "payments": true, "journals": true}

type JournalLine struct {
	AccountID int64   `json:"account_id"`
	Debit     float64 `json:"debit"`
	Credit    float64 `json:"credit"`
}

type ItemLine struct {
	ProductID int64   `json:"product_id"`
	Quantity  float64 `json:"quantity"`
	Rate      float64 `json:"rate"`
}

func cents(v float64) float64 { return math.Round(v*100) / 100 }

// postJournal is the single place where journal entries are written.
func postJournal(tx *sql.Tx, prefix, date, memo string, lines []JournalLine) (string, error) {
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return "", errors.New("enter a valid date")
	}
	var debit, credit float64
	for _, l := range lines {
		if l.AccountID <= 0 || l.Debit < 0 || l.Credit < 0 || (cents(l.Debit) > 0) == (cents(l.Credit) > 0) {
			return "", errors.New("each line needs an account and either a debit or a credit")
		}
		debit += cents(l.Debit)
		credit += cents(l.Credit)
	}
	if len(lines) < 2 || cents(debit) != cents(credit) {
		return "", errors.New("total debit must equal total credit")
	}
	var next int
	if err := tx.QueryRow(`SELECT COUNT(*)+1 FROM journal_entries WHERE entry_no LIKE ?`, prefix+"-%").Scan(&next); err != nil {
		return "", err
	}
	no := fmt.Sprintf("%s-%06d", prefix, next)
	res, err := tx.Exec(`INSERT INTO journal_entries(entry_no,entry_date,memo) VALUES(?,?,?)`, no, date, memo)
	if err != nil {
		return "", err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return "", err
	}
	for _, l := range lines {
		if _, err = tx.Exec(`INSERT INTO journal_lines(journal_id,account_id,debit,credit) VALUES(?,?,?,?)`, id, l.AccountID, cents(l.Debit), cents(l.Credit)); err != nil {
			return "", err
		}
	}
	return no, nil
}

func accountByCode(tx *sql.Tx, code string) (id int64, err error) {
	err = tx.QueryRow(`SELECT id FROM accounts WHERE code=?`, code).Scan(&id)
	return
}

// transfer posts a two-line entry between accounts identified by id.
func transfer(tx *sql.Tx, prefix, date, memo string, debitID, creditID int64, amount float64) error {
	if cents(amount) <= 0 {
		return nil
	}
	_, err := postJournal(tx, prefix, date, memo, []JournalLine{{debitID, amount, 0}, {creditID, 0, amount}})
	return err
}

// inTx checks the permission, runs fn in one transaction and records the audit entry.
func (s *ERPService) inTx(permission, module string, fn func(*sql.Tx) error) error {
	if err := s.require(permission); err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	s.recordAudit("create", module, 0, "posted")
	return nil
}

// PostJournalEntry saves a manual, balanced journal entry.
func (s *ERPService) PostJournalEntry(date, memo string, lines []JournalLine) error {
	return s.inTx("journals.create", "journals", func(tx *sql.Tx) error {
		_, err := postJournal(tx, "JE", date, memo, lines)
		return err
	})
}

// PostVoucher saves a receipt (money in) or payment (money out) against any account.
func (s *ERPService) PostVoucher(kind, date, memo string, accountID, cashID int64, amount float64) error {
	return s.inTx("payments.create", "payments", func(tx *sql.Tx) error {
		if amount <= 0 || accountID == cashID {
			return errors.New("enter an amount and two different accounts")
		}
		switch kind {
		case "Receipt":
			return transfer(tx, "RV", date, memo, cashID, accountID, amount)
		case "Payment":
			return transfer(tx, "PV", date, memo, accountID, cashID, amount)
		}
		return errors.New("select Receipt or Payment")
	})
}

// PostGRN receives stock from a supplier. The GRN is also the purchase bill.
func (s *ERPService) PostGRN(supplierID int64, date, notes string, items []ItemLine) error {
	return s.inTx("grn.create", "grn", func(tx *sql.Tx) error {
		if len(items) == 0 {
			return errors.New("add at least one product")
		}
		if err := s.syncPartyAccount(tx, "suppliers", supplierID); err != nil {
			return errors.New("select a supplier")
		}
		var name string
		var payable int64
		if err := tx.QueryRow(`SELECT name,account_id FROM suppliers WHERE id=?`, supplierID).Scan(&name, &payable); err != nil {
			return err
		}
		no := fmt.Sprintf("GRN-%d", time.Now().UnixNano())
		var total, qty float64
		for _, it := range items {
			if it.Quantity <= 0 || it.Rate < 0 {
				return errors.New("enter a valid quantity and rate")
			}
			res, err := tx.Exec(`UPDATE products SET stock_qty=stock_qty+?, purchase_price=? WHERE id=?`, it.Quantity, it.Rate, it.ProductID)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n != 1 {
				return errors.New("product not found")
			}
			if _, err = tx.Exec(`INSERT INTO stock_movements(product_id,movement_date,movement_type,quantity,reference,notes) VALUES(?,?,?,?,?,?)`, it.ProductID, date, "In", it.Quantity, no, "Goods received"); err != nil {
				return err
			}
			total += cents(it.Quantity * it.Rate)
			qty += it.Quantity
		}
		if _, err := tx.Exec(`INSERT INTO grn(grn_no,supplier_name,received_date,total_qty,notes) VALUES(?,?,?,?,?)`, no, name, date, qty, notes); err != nil {
			return err
		}
		inventory, err := accountByCode(tx, "1200")
		if err != nil {
			return err
		}
		return transfer(tx, "GJ", date, "Goods received "+no, inventory, payable, total)
	})
}

// PostSalesReturn returns one product from an invoice and reverses revenue and cost.
func (s *ERPService) PostSalesReturn(invoiceNo string, productID int64, quantity float64, date, reason string) error {
	return s.inTx("returns.create", "returns", func(tx *sql.Tx) error {
		if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS return_lines (invoice_no TEXT NOT NULL, product_id INTEGER NOT NULL, quantity REAL NOT NULL)`); err != nil {
			return err
		}
		var sold, value, returned, cost float64
		var customer sql.NullInt64
		var paid float64
		err := tx.QueryRow(`SELECT COALESCE(SUM(l.quantity),0),COALESCE(SUM(l.line_total),0),MAX(i.customer_id),COALESCE(MAX(i.paid),0) FROM sales_lines l JOIN sales_invoices i ON i.id=l.invoice_id WHERE i.invoice_no=? AND l.product_id=?`, invoiceNo, productID).Scan(&sold, &value, &customer, &paid)
		if err != nil {
			return err
		}
		if err = tx.QueryRow(`SELECT COALESCE(SUM(quantity),0) FROM return_lines WHERE invoice_no=? AND product_id=?`, invoiceNo, productID).Scan(&returned); err != nil {
			return err
		}
		if quantity <= 0 || quantity > sold-returned {
			return fmt.Errorf("return quantity must be between 0 and %.3f", sold-returned)
		}
		amount := cents(value / sold * quantity)
		// Cash sales are refunded from cash; credit sales reduce the customer balance.
		creditID, err := accountByCode(tx, "1300")
		if paid == 0 && customer.Valid {
			err = tx.QueryRow(`SELECT account_id FROM customers WHERE id=?`, customer.Int64).Scan(&creditID)
		}
		if err != nil {
			return err
		}
		revenue, err := accountByCode(tx, "4100")
		if err != nil {
			return err
		}
		no := fmt.Sprintf("SR-%d", time.Now().UnixNano())
		if err = transfer(tx, "SR", date, "Sales return "+invoiceNo, revenue, creditID, amount); err != nil {
			return err
		}
		if err = tx.QueryRow(`SELECT COALESCE(purchase_price,0) FROM products WHERE id=?`, productID).Scan(&cost); err != nil {
			return err
		}
		if err = postCost(tx, date, "Cost of return "+invoiceNo, cost*quantity, true); err != nil {
			return err
		}
		for _, q := range []struct {
			sql  string
			args []any
		}{
			{`UPDATE products SET stock_qty=stock_qty+? WHERE id=?`, []any{quantity, productID}},
			{`INSERT INTO stock_movements(product_id,movement_date,movement_type,quantity,reference,notes) VALUES(?,?,?,?,?,?)`, []any{productID, date, "In", quantity, no, "Sales return"}},
			{`INSERT INTO return_lines(invoice_no,product_id,quantity) VALUES(?,?,?)`, []any{invoiceNo, productID, quantity}},
			{`INSERT INTO returns(return_no,return_type,party_name,return_date,reference_no,amount,reason) VALUES(?,?,?,?,?,?,?)`, []any{no, "Sales", "", date, invoiceNo, amount, reason}},
		} {
			if _, err = tx.Exec(q.sql, q.args...); err != nil {
				return err
			}
		}
		return nil
	})
}

// postCost moves value between Inventory and Cost of Goods Sold.
func postCost(tx *sql.Tx, date, memo string, amount float64, reverse bool) error {
	cogs, err := accountByCode(tx, "5100")
	if err != nil {
		return err
	}
	inventory, err := accountByCode(tx, "1200")
	if err != nil {
		return err
	}
	if reverse {
		cogs, inventory = inventory, cogs
	}
	return transfer(tx, "CG", date, memo, cogs, inventory, amount)
}

// Report returns rows for "ledger", "profit_loss" or "balance_sheet".
func (s *ERPService) Report(kind, from, to string, accountID int64) ([]map[string]any, error) {
	if err := s.require("accounts.view"); err != nil {
		return nil, err
	}
	out := []map[string]any{}
	row := func(label string, debit, credit, balance float64) {
		out = append(out, map[string]any{"label": label, "debit": cents(debit), "credit": cents(credit), "balance": cents(balance)})
	}
	if kind == "ledger" {
		var opening, before float64
		var typ string
		if err := s.db.QueryRow(`SELECT type,COALESCE(opening_balance,0) FROM accounts WHERE id=?`, accountID).Scan(&typ, &opening); err != nil {
			return nil, errors.New("select an account")
		}
		sign := 1.0
		if !strings.EqualFold(typ, "Asset") && !strings.EqualFold(typ, "Expense") {
			sign = -1
		}
		if err := s.db.QueryRow(`SELECT COALESCE(SUM(l.debit-l.credit),0) FROM journal_lines l JOIN journal_entries j ON j.id=l.journal_id WHERE l.account_id=? AND j.entry_date<?`, accountID, from).Scan(&before); err != nil {
			return nil, err
		}
		balance := opening + sign*before
		row("Opening balance", 0, 0, balance)
		rows, err := s.db.Query(`SELECT j.entry_date||' · '||j.entry_no||' · '||COALESCE(j.memo,''),l.debit,l.credit FROM journal_lines l JOIN journal_entries j ON j.id=l.journal_id WHERE l.account_id=? AND j.entry_date BETWEEN ? AND ? ORDER BY j.entry_date,j.id`, accountID, from, to)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var label string
			var d, c float64
			if err = rows.Scan(&label, &d, &c); err != nil {
				return nil, err
			}
			balance += sign * (d - c)
			row(label, d, c, balance)
		}
		return out, rows.Err()
	}
	start := from
	if kind == "balance_sheet" {
		start = "0000-01-01"
	}
	rows, err := s.db.Query(`SELECT a.name,a.type,COALESCE(a.opening_balance,0),COALESCE(SUM(CASE WHEN j.entry_date BETWEEN ? AND ? THEN l.debit-l.credit ELSE 0 END),0) FROM accounts a LEFT JOIN journal_lines l ON l.account_id=a.id LEFT JOIN journal_entries j ON j.id=l.journal_id GROUP BY a.id ORDER BY a.code`, start, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var income, expense, assets, claims float64
	for rows.Next() {
		var name, typ string
		var opening, net float64
		if err = rows.Scan(&name, &typ, &opening, &net); err != nil {
			return nil, err
		}
		t := strings.ToLower(typ)
		pl := t == "income" || t == "revenue" || t == "expense"
		if t != "asset" && t != "expense" {
			net = -net
		}
		if kind == "balance_sheet" && !pl {
			net += opening
		}
		if t == "expense" {
			expense += net
		} else if pl {
			income += net
		} else if t == "asset" {
			assets += net
		} else {
			claims += net
		}
		if cents(net) != 0 && pl == (kind == "profit_loss") {
			row(typ+": "+name, 0, 0, net)
		}
	}
	if kind == "profit_loss" {
		row("Net profit", 0, 0, income-expense)
		return out, rows.Err()
	}
	row("Current earnings", 0, 0, income-expense)
	if diff := assets - claims - (income - expense); cents(diff) != 0 {
		row("Opening balance equity", 0, 0, diff)
	}
	row("Total assets", 0, 0, assets)
	row("Total liabilities and equity", 0, 0, assets)
	return out, rows.Err()
}

// ListVouchers returns receipt and payment vouchers, newest first.
func (s *ERPService) ListVouchers() ([]map[string]any, error) {
	if err := s.require("payments.view"); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT j.entry_no,j.entry_date,COALESCE(j.memo,''),da.name,ca.name,d.debit FROM journal_entries j
		JOIN journal_lines d ON d.journal_id=j.id AND d.debit>0 JOIN accounts da ON da.id=d.account_id
		JOIN journal_lines c ON c.journal_id=j.id AND c.credit>0 JOIN accounts ca ON ca.id=c.account_id
		WHERE j.entry_no LIKE 'RV-%' OR j.entry_no LIKE 'PV-%' ORDER BY j.id DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var no, date, memo, debit, credit string
		var amount float64
		if err = rows.Scan(&no, &date, &memo, &debit, &credit, &amount); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"no": no, "date": date, "memo": memo, "debit": debit, "credit": credit, "amount": amount})
	}
	return out, rows.Err()
}

// ListJournalLines returns every journal line, newest entry first.
func (s *ERPService) ListJournalLines() ([]map[string]any, error) {
	if err := s.require("journals.view"); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT j.entry_no,j.entry_date,COALESCE(j.memo,''),a.code||' · '||a.name,l.debit,l.credit FROM journal_lines l
		JOIN journal_entries j ON j.id=l.journal_id JOIN accounts a ON a.id=l.account_id ORDER BY j.id DESC,l.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var no, date, memo, account string
		var debit, credit float64
		if err = rows.Scan(&no, &date, &memo, &account, &debit, &credit); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"no": no, "date": date, "memo": memo, "account": account, "debit": debit, "credit": credit})
	}
	return out, rows.Err()
}
