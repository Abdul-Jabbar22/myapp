package erp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const passwordRounds = 120000

type ERPService struct {
	db           *sql.DB
	dbPath       string
	mu           sync.RWMutex
	userID       int64
	sessionToken string
	cloud        *CloudBackup
}

func openERPDatabase(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if _, err = db.Exec(`PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000;`); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
func sqlOpenForCheck(path string) (*sql.DB, error) { return openERPDatabase(path) }

func NewERPService() (*ERPService, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, "MyERP")
	if err = os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	// Use a new database filename for the fresh-install release. Existing erp.db
	// files are deliberately left untouched and are never silently reused.
	path := filepath.Join(dir, "myerp-fresh.db")
	db, err := openERPDatabase(path)
	if err != nil {
		return nil, err
	}
	s := &ERPService{db: db, dbPath: path}
	if err = s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	cloud, err := newCloudBackup(s)
	if err != nil {
		db.Close()
		return nil, err
	}
	s.cloud = cloud
	go cloud.RunScheduler()
	return s, nil
}

func columnExists(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, typ string
		var notnull, pk int
		var def any
		if err = rows.Scan(&cid, &name, &typ, &notnull, &def, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}
func ensureColumn(db *sql.DB, table, column, definition string) error {
	ok, e := columnExists(db, table, column)
	if e != nil {
		return e
	}
	if !ok {
		_, e = db.Exec("ALTER TABLE " + table + " ADD COLUMN " + column + " " + definition)
	}
	return e
}

func (s *ERPService) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS customers (id INTEGER PRIMARY KEY AUTOINCREMENT, code TEXT NOT NULL UNIQUE, name TEXT NOT NULL, phone TEXT DEFAULT '', email TEXT DEFAULT '', address TEXT DEFAULT '', opening_balance REAL NOT NULL DEFAULT 0, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS suppliers (id INTEGER PRIMARY KEY AUTOINCREMENT, code TEXT NOT NULL UNIQUE, name TEXT NOT NULL, phone TEXT DEFAULT '', email TEXT DEFAULT '', address TEXT DEFAULT '', opening_balance REAL NOT NULL DEFAULT 0, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS products (id INTEGER PRIMARY KEY AUTOINCREMENT, sku TEXT NOT NULL UNIQUE, name TEXT NOT NULL, category TEXT DEFAULT '', unit TEXT NOT NULL DEFAULT 'pcs', purchase_price REAL NOT NULL DEFAULT 0, sale_price REAL NOT NULL DEFAULT 0, stock_qty REAL NOT NULL DEFAULT 0, reorder_level REAL NOT NULL DEFAULT 0, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS purchase_orders (id INTEGER PRIMARY KEY AUTOINCREMENT, po_no TEXT NOT NULL UNIQUE, supplier_name TEXT NOT NULL, order_date TEXT NOT NULL, expected_date TEXT DEFAULT '', total REAL NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'Draft', notes TEXT DEFAULT '', created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS grn (id INTEGER PRIMARY KEY AUTOINCREMENT, grn_no TEXT NOT NULL UNIQUE, po_no TEXT DEFAULT '', supplier_name TEXT DEFAULT '', received_date TEXT NOT NULL, total_qty REAL NOT NULL DEFAULT 0, notes TEXT DEFAULT '', created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS returns (id INTEGER PRIMARY KEY AUTOINCREMENT, return_no TEXT NOT NULL UNIQUE, return_type TEXT NOT NULL, party_name TEXT NOT NULL, return_date TEXT NOT NULL, reference_no TEXT DEFAULT '', amount REAL NOT NULL DEFAULT 0, reason TEXT DEFAULT '', created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS sales_invoices (id INTEGER PRIMARY KEY AUTOINCREMENT, invoice_no TEXT NOT NULL UNIQUE, customer_id INTEGER, invoice_date TEXT NOT NULL, due_date TEXT DEFAULT '', subtotal REAL NOT NULL DEFAULT 0, tax REAL NOT NULL DEFAULT 0, unit_rate REAL NOT NULL DEFAULT 0, discount REAL NOT NULL DEFAULT 0, total REAL NOT NULL DEFAULT 0, paid REAL NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'Unpaid', notes TEXT DEFAULT '', created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, FOREIGN KEY(customer_id) REFERENCES customers(id))`,
		`CREATE TABLE IF NOT EXISTS sales_lines (id INTEGER PRIMARY KEY AUTOINCREMENT, invoice_id INTEGER NOT NULL, product_id INTEGER NOT NULL, product_name TEXT NOT NULL, quantity REAL NOT NULL, unit_rate REAL NOT NULL, discount REAL NOT NULL DEFAULT 0, line_total REAL NOT NULL, FOREIGN KEY(invoice_id) REFERENCES sales_invoices(id) ON DELETE CASCADE, FOREIGN KEY(product_id) REFERENCES products(id))`,
		`CREATE TABLE IF NOT EXISTS purchase_invoices (id INTEGER PRIMARY KEY AUTOINCREMENT, invoice_no TEXT NOT NULL UNIQUE, supplier_id INTEGER, invoice_date TEXT NOT NULL, due_date TEXT DEFAULT '', subtotal REAL NOT NULL DEFAULT 0, tax REAL NOT NULL DEFAULT 0, total REAL NOT NULL DEFAULT 0, paid REAL NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'Unpaid', notes TEXT DEFAULT '', created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, FOREIGN KEY(supplier_id) REFERENCES suppliers(id))`,
		`CREATE TABLE IF NOT EXISTS accounts (id INTEGER PRIMARY KEY AUTOINCREMENT, code TEXT NOT NULL UNIQUE, name TEXT NOT NULL, type TEXT NOT NULL, opening_balance REAL NOT NULL DEFAULT 0, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS payments (id INTEGER PRIMARY KEY AUTOINCREMENT, payment_no TEXT NOT NULL UNIQUE, payment_date TEXT NOT NULL, party_type TEXT NOT NULL, party_id INTEGER, direction TEXT NOT NULL, amount REAL NOT NULL, method TEXT NOT NULL DEFAULT 'Cash', reference TEXT DEFAULT '', notes TEXT DEFAULT '', created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS journal_entries (id INTEGER PRIMARY KEY AUTOINCREMENT, entry_no TEXT NOT NULL UNIQUE, entry_date TEXT NOT NULL, memo TEXT DEFAULT '', created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS journal_lines (id INTEGER PRIMARY KEY AUTOINCREMENT, journal_id INTEGER NOT NULL, account_id INTEGER NOT NULL, debit REAL NOT NULL DEFAULT 0, credit REAL NOT NULL DEFAULT 0, FOREIGN KEY(journal_id) REFERENCES journal_entries(id) ON DELETE CASCADE, FOREIGN KEY(account_id) REFERENCES accounts(id))`,
		`CREATE TABLE IF NOT EXISTS stock_movements (id INTEGER PRIMARY KEY AUTOINCREMENT, product_id INTEGER NOT NULL, movement_date TEXT NOT NULL, movement_type TEXT NOT NULL, quantity REAL NOT NULL, reference TEXT DEFAULT '', notes TEXT DEFAULT '', FOREIGN KEY(product_id) REFERENCES products(id))`,
		`CREATE TABLE IF NOT EXISTS roles (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, description TEXT DEFAULT '', is_system INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS permissions (id INTEGER PRIMARY KEY AUTOINCREMENT, code TEXT NOT NULL UNIQUE, module TEXT NOT NULL, action TEXT NOT NULL, description TEXT DEFAULT '')`,
		`CREATE TABLE IF NOT EXISTS role_permissions (role_id INTEGER NOT NULL, permission_id INTEGER NOT NULL, PRIMARY KEY(role_id,permission_id), FOREIGN KEY(role_id) REFERENCES roles(id) ON DELETE CASCADE, FOREIGN KEY(permission_id) REFERENCES permissions(id) ON DELETE CASCADE)`,
		`CREATE TABLE IF NOT EXISTS app_settings (key TEXT PRIMARY KEY, value TEXT NOT NULL DEFAULT '')`,
		`CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, email TEXT NOT NULL UNIQUE COLLATE NOCASE, password_hash TEXT NOT NULL, is_active INTEGER NOT NULL DEFAULT 1, role_id INTEGER NOT NULL, must_change_password INTEGER NOT NULL DEFAULT 0, last_login_at TEXT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, FOREIGN KEY(role_id) REFERENCES roles(id))`,
		`CREATE TABLE IF NOT EXISTS audit_logs (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER, action TEXT NOT NULL, module TEXT NOT NULL, record_id INTEGER, details TEXT DEFAULT '', created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, FOREIGN KEY(user_id) REFERENCES users(id))`,
		`CREATE INDEX IF NOT EXISTS idx_sales_date ON sales_invoices(invoice_date)`, `CREATE INDEX IF NOT EXISTS idx_purchase_date ON purchase_invoices(invoice_date)`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	for _, c := range []struct{ t, n, d string }{{"accounts", "parent_id", "INTEGER REFERENCES accounts(id)"}, {"accounts", "party_type", "TEXT DEFAULT ''"}, {"accounts", "party_id", "INTEGER"}, {"accounts", "is_system", "INTEGER NOT NULL DEFAULT 0"}, {"customers", "account_id", "INTEGER REFERENCES accounts(id)"}, {"suppliers", "account_id", "INTEGER REFERENCES accounts(id)"}, {"users", "must_change_password", "INTEGER NOT NULL DEFAULT 0"}, {"sales_invoices", "unit_rate", "REAL NOT NULL DEFAULT 0"}, {"sales_invoices", "discount", "REAL NOT NULL DEFAULT 0"}} {
		if err := ensureColumn(s.db, c.t, c.n, c.d); err != nil {
			return err
		}
	}
	return s.seedSecurityAndCOA()
}

var modules = []string{"dashboard", "customers", "suppliers", "products", "sales", "purchases", "purchase_orders", "grn", "returns", "payments", "stock", "accounts", "journals", "users", "roles", "audit"}

func (s *ERPService) seedSecurityAndCOA() error {
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	// Upgrade the starter chart of accounts without losing existing ledger IDs or balances.
	legacyMoves := []struct{ oldCode, oldName, newCode, newName string }{
		{"1000", "Cash", "1300", "Cash and Bank"},
		{"2000", "Accounts Payable", "2100", "Accounts Payable"},
		{"4000", "Sales Revenue", "4100", "Sales Revenue"},
		{"5000", "Cost of Goods Sold", "5100", "Cost of Goods Sold"},
	}
	for _, move := range legacyMoves {
		query := `UPDATE accounts SET code=?,name=?,is_system=1 WHERE code=? AND name=? AND NOT EXISTS(SELECT 1 FROM accounts WHERE code=?)`
		if _, e = tx.Exec(query, move.newCode, move.newName, move.oldCode, move.oldName, move.newCode); e != nil {
			return e
		}
	}
	_, _ = tx.Exec(`UPDATE accounts SET name='Equity',is_system=1 WHERE code='3000' AND name='Owner Equity'`)
	_, _ = tx.Exec(`UPDATE accounts SET is_system=1 WHERE code IN ('1100','1200')`)
	coa := []struct{ code, name, typ string }{{"1000", "Assets", "Asset"}, {"1100", "Accounts Receivable", "Asset"}, {"1200", "Inventory", "Asset"}, {"1300", "Cash and Bank", "Asset"}, {"2000", "Liabilities", "Liability"}, {"2100", "Accounts Payable", "Liability"}, {"3000", "Equity", "Equity"}, {"4000", "Income", "Income"}, {"4100", "Sales Revenue", "Income"}, {"5000", "Expenses", "Expense"}, {"5100", "Cost of Goods Sold", "Expense"}}
	for _, a := range coa {
		if _, e = tx.Exec(`INSERT OR IGNORE INTO accounts(code,name,type,is_system) VALUES(?,?,?,1)`, a.code, a.name, a.typ); e != nil {
			return e
		}
	}
	for _, m := range modules {
		acts := []string{"view", "create", "edit", "delete"}
		if m == "dashboard" || m == "audit" {
			acts = []string{"view"}
		}
		if m == "users" || m == "roles" {
			acts = []string{"manage"}
		}
		for _, a := range acts {
			code := m + "." + a
			if _, e = tx.Exec(`INSERT OR IGNORE INTO permissions(code,module,action,description) VALUES(?,?,?,?)`, code, m, a, strings.Title(a)+" "+m); e != nil {
				return e
			}
		}
	}
	var roleID int64
	e = tx.QueryRow(`SELECT id FROM roles WHERE name='Super Admin'`).Scan(&roleID)
	if errors.Is(e, sql.ErrNoRows) {
		res, er := tx.Exec(`INSERT INTO roles(name,description,is_system) VALUES('Super Admin','Full system access',1)`)
		if er != nil {
			return er
		}
		roleID, _ = res.LastInsertId()
	} else if e != nil {
		return e
	}
	if _, e = tx.Exec(`INSERT OR IGNORE INTO role_permissions(role_id,permission_id) SELECT ?,id FROM permissions`, roleID); e != nil {
		return e
	}
	// Keep control accounts in a conventional parent/child hierarchy.
	_, _ = tx.Exec(`UPDATE accounts SET is_system=1 WHERE code IN ('1000','1100','1200','1300','2000','2100','3000','4000','4100','5000','5100')`)
	_, _ = tx.Exec(`UPDATE accounts SET parent_id=(SELECT id FROM accounts WHERE code='1000') WHERE code IN ('1100','1200','1300')`)
	_, _ = tx.Exec(`UPDATE accounts SET parent_id=(SELECT id FROM accounts WHERE code='2000') WHERE code='2100'`)
	_, _ = tx.Exec(`UPDATE accounts SET parent_id=(SELECT id FROM accounts WHERE code='4000') WHERE code='4100'`)
	_, _ = tx.Exec(`UPDATE accounts SET parent_id=(SELECT id FROM accounts WHERE code='5000') WHERE code='5100'`)
	// Do not ship a predictable administrator credential. The first administrator
	// is provisioned interactively through SetupAdmin on the first launch.
	return tx.Commit()
}

func pbkdf2(password, salt []byte, iterations, keyLen int) []byte {
	var out []byte
	for block := 1; len(out) < keyLen; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < iterations; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}
func hashPassword(p string) (string, error) {
	salt := make([]byte, 16)
	if _, e := rand.Read(salt); e != nil {
		return "", e
	}
	key := pbkdf2([]byte(p), salt, passwordRounds, 32)
	return fmt.Sprintf("pbkdf2_sha256$%d$%s$%s", passwordRounds, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}
func verifyPassword(p, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2_sha256" {
		return false
	}
	var rounds int
	if _, e := fmt.Sscanf(parts[1], "%d", &rounds); e != nil || rounds < 10000 || rounds > 1000000 {
		return false
	}
	salt, e := base64.RawStdEncoding.DecodeString(parts[2])
	if e != nil {
		return false
	}
	want, e := base64.RawStdEncoding.DecodeString(parts[3])
	if e != nil {
		return false
	}
	got := pbkdf2([]byte(p), salt, rounds, len(want))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// SetupRequired reports whether this database still needs its first administrator.
func (s *ERPService) SetupRequired() (bool, error) {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return false, err
	}
	return count == 0, nil
}

// SetupAdmin provisions the first administrator exactly once on a fresh database.
func (s *ERPService) SetupAdmin(name, email, password string) error {
	if err := s.requireActivation(); err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" || email == "" || len(password) < 10 {
		return errors.New("name, email and a password of at least 10 characters are required")
	}
	if !strings.Contains(email, "@") {
		return errors.New("enter a valid email address")
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return errors.New("initial administrator has already been created")
	}
	var roleID int64
	if err = tx.QueryRow(`SELECT id FROM roles WHERE name='Super Admin'`).Scan(&roleID); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT INTO users(name,email,password_hash,role_id,must_change_password) VALUES(?,?,?,?,0)`, name, email, hash, roleID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *ERPService) Login(email, password string) (map[string]any, error) {
	var id int64
	var hash string
	var active int
	if err := s.requireActivation(); err != nil {
		return nil, err
	}
	e := s.db.QueryRow(`SELECT id,password_hash,is_active FROM users WHERE email=? COLLATE NOCASE`, strings.TrimSpace(email)).Scan(&id, &hash, &active)
	if e != nil || active != 1 || !verifyPassword(password, hash) {
		return nil, errors.New("invalid email or password")
	}
	tokenBytes := make([]byte, 32)
	if _, e = rand.Read(tokenBytes); e != nil {
		return nil, e
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	s.mu.Lock()
	s.userID = id
	s.sessionToken = token
	s.mu.Unlock()
	_, _ = s.db.Exec(`UPDATE users SET last_login_at=CURRENT_TIMESTAMP WHERE id=?`, id)
	s.recordAudit("login", "auth", id, "user signed in")
	return s.CurrentUser(), nil
}
func (s *ERPService) Logout() {
	s.mu.RLock()
	id := s.userID
	s.mu.RUnlock()
	if id > 0 {
		s.recordAudit("logout", "auth", id, "user signed out")
	}
	s.mu.Lock()
	s.userID = 0
	s.sessionToken = ""
	s.mu.Unlock()
}
func (s *ERPService) CurrentUser() map[string]any {
	s.mu.RLock()
	id := s.userID
	s.mu.RUnlock()
	if id == 0 {
		return nil
	}
	var name, email, role string
	var mustChange int
	if e := s.db.QueryRow(`SELECT u.name,u.email,r.name,u.must_change_password FROM users u JOIN roles r ON r.id=u.role_id WHERE u.id=? AND u.is_active=1`, id).Scan(&name, &email, &role, &mustChange); e != nil {
		return nil
	}
	rows, _ := s.db.Query(`SELECT p.code FROM permissions p JOIN role_permissions rp ON rp.permission_id=p.id JOIN users u ON u.role_id=rp.role_id WHERE u.id=? ORDER BY p.code`, id)
	perms := []string{}
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var p string
			if rows.Scan(&p) == nil {
				perms = append(perms, p)
			}
		}
	}
	return map[string]any{"id": id, "name": name, "email": email, "role": role, "permissions": perms, "must_change_password": mustChange == 1}
}
func (s *ERPService) require(permission string) error {
	u := s.CurrentUser()
	if u == nil {
		return errors.New("authentication required; please sign in")
	}
	if forced, ok := u["must_change_password"].(bool); ok && forced {
		return errors.New("change your initial password before using the ERP")
	}
	for _, p := range u["permissions"].([]string) {
		if p == permission {
			return nil
		}
	}
	return fmt.Errorf("permission denied: %s", permission)
}

var moduleTables = map[string]struct{ table, order string }{"customers": {"customers", "name"}, "suppliers": {"suppliers", "name"}, "products": {"products", "name"}, "sales": {"sales_invoices", "invoice_date DESC,id DESC"}, "purchases": {"purchase_invoices", "invoice_date DESC,id DESC"}, "purchase_orders": {"purchase_orders", "order_date DESC,id DESC"}, "grn": {"grn", "received_date DESC,id DESC"}, "returns": {"returns", "return_date DESC,id DESC"}, "accounts": {"accounts", "code"}, "payments": {"payments", "payment_date DESC,id DESC"}, "journals": {"journal_entries", "entry_date DESC,id DESC"}, "stock": {"stock_movements", "movement_date DESC,id DESC"}, "audit": {"audit_logs", "created_at DESC,id DESC"}}
var allowedColumns = map[string][]string{"customers": {"code", "name", "phone", "email", "address", "opening_balance"}, "suppliers": {"code", "name", "phone", "email", "address", "opening_balance"}, "products": {"sku", "name", "category", "unit", "purchase_price", "sale_price", "stock_qty", "reorder_level"}, "sales": {"invoice_no", "customer_id", "invoice_date", "due_date", "unit_rate", "discount", "subtotal", "tax", "total", "paid", "status", "notes"}, "purchases": {"invoice_no", "supplier_id", "invoice_date", "due_date", "subtotal", "tax", "total", "paid", "status", "notes"}, "purchase_orders": {"po_no", "supplier_name", "order_date", "expected_date", "total", "status", "notes"}, "grn": {"grn_no", "po_no", "supplier_name", "received_date", "total_qty", "notes"}, "returns": {"return_no", "return_type", "party_name", "return_date", "reference_no", "amount", "reason"}, "accounts": {"code", "name", "type", "opening_balance", "parent_id"}, "payments": {"payment_no", "payment_date", "party_type", "party_id", "direction", "amount", "method", "reference", "notes"}, "journals": {"entry_no", "entry_date", "memo"}, "stock": {"product_id", "movement_date", "movement_type", "quantity", "reference", "notes"}}

func intValue(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case string:
		var x int64
		fmt.Sscan(n, &x)
		return x
	}
	return 0
}
func (s *ERPService) recordAudit(action, module string, recordID int64, details string) {
	s.mu.RLock()
	uid := s.userID
	s.mu.RUnlock()
	if uid > 0 {
		_, _ = s.db.Exec(`INSERT INTO audit_logs(user_id,action,module,record_id,details) VALUES(?,?,?,?,?)`, uid, action, module, recordID, details)
	}
}

func (s *ERPService) ListRecords(module string) ([]map[string]any, error) {
	if _, ok := moduleTables[module]; !ok {
		return nil, errors.New("unknown module")
	}
	if e := s.require(module + ".view"); e != nil {
		return nil, e
	}
	cfg := moduleTables[module]
	query := "SELECT * FROM " + cfg.table + " ORDER BY " + cfg.order + " LIMIT 1000"
	if module == "audit" {
		query = `SELECT l.id,l.action,l.module,l.record_id,l.details,l.created_at,COALESCE(u.name,'Deleted user') AS user_name FROM audit_logs l LEFT JOIN users u ON u.id=l.user_id ORDER BY l.created_at DESC,l.id DESC LIMIT 1000`
	}
	if module == "accounts" {
		query = `SELECT a.*,p.name AS parent_name FROM accounts a LEFT JOIN accounts p ON p.id=a.parent_id ORDER BY a.code LIMIT 1000`
	}
	rows, e := s.db.Query(query)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	cols, e := rows.Columns()
	if e != nil {
		return nil, e
	}
	out := []map[string]any{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptr := make([]any, len(cols))
		for i := range vals {
			ptr[i] = &vals[i]
		}
		if e = rows.Scan(ptr...); e != nil {
			return nil, e
		}
		r := map[string]any{}
		for i, c := range cols {
			if b, ok := vals[i].([]byte); ok {
				r[c] = string(b)
			} else {
				r[c] = vals[i]
			}
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *ERPService) SavePOSSale(header map[string]any, lines []map[string]any) (map[string]any, error) {
	if err := s.require("sales.create"); err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, errors.New("add at least one product to the sale")
	}
	invoiceNo := strings.TrimSpace(fmt.Sprint(header["invoice_no"]))
	if invoiceNo == "" || invoiceNo == "<nil>" {
		return nil, errors.New("invoice number is required")
	}
	invoiceDate := strings.TrimSpace(fmt.Sprint(header["invoice_date"]))
	if invoiceDate == "" || invoiceDate == "<nil>" {
		invoiceDate = time.Now().Format("2006-01-02")
	}
	customerID := intValue(header["customer_id"])
	mode := fmt.Sprint(header["payment_mode"])
	if mode != "Cash" && mode != "Credit" {
		return nil, errors.New("select Cash or Credit as payment mode")
	}
	if mode == "Credit" && customerID <= 0 {
		return nil, errors.New("select a customer for a credit sale")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var subtotal, totalDiscount float64
	type lineValue struct {
		productID                  int64
		name                       string
		qty, rate, discount, total float64
	}
	clean := make([]lineValue, 0, len(lines))
	for _, line := range lines {
		pid := intValue(line["product_id"])
		qty := floatValue(line["quantity"])
		rate := floatValue(line["unit_rate"])
		discount := floatValue(line["discount"])
		if pid <= 0 || qty <= 0 || rate < 0 || discount < 0 {
			return nil, errors.New("each sale line needs a product, positive quantity and valid rate/discount")
		}
		var name string
		if err = tx.QueryRow(`SELECT name FROM products WHERE id=?`, pid).Scan(&name); err != nil {
			return nil, fmt.Errorf("product not found: %w", err)
		}
		lineTotal := qty*rate - discount
		if lineTotal < 0 {
			return nil, errors.New("line discount cannot exceed line value")
		}
		subtotal += qty * rate
		totalDiscount += discount
		clean = append(clean, lineValue{pid, name, qty, rate, discount, lineTotal})
	}
	// Money is kept to two decimals so invoices and journals always agree.
	subtotal = math.Round(subtotal*100) / 100
	totalDiscount = math.Round(totalDiscount*100) / 100
	total := math.Round((subtotal-totalDiscount)*100) / 100
	paid, status := 0.0, "Unpaid"
	if mode == "Cash" {
		paid, status = total, "Paid"
	}
	res, err := tx.Exec(`INSERT INTO sales_invoices(invoice_no,customer_id,invoice_date,subtotal,discount,total,paid,status,notes) VALUES(?,?,?,?,?,?,?,?,?)`, invoiceNo, nullableID(customerID), invoiceDate, subtotal, totalDiscount, total, paid, status, fmt.Sprint(header["notes"]))
	if err != nil {
		return nil, err
	}
	invoiceID, _ := res.LastInsertId()
	for _, line := range clean {
		var available float64
		if err = tx.QueryRow(`SELECT stock_qty FROM products WHERE id=?`, line.productID).Scan(&available); err != nil {
			return nil, err
		}
		if available < line.qty {
			return nil, fmt.Errorf("insufficient stock for %s: available %.3f, requested %.3f", line.name, available, line.qty)
		}
		if _, err = tx.Exec(`INSERT INTO sales_lines(invoice_id,product_id,product_name,quantity,unit_rate,discount,line_total) VALUES(?,?,?,?,?,?,?)`, invoiceID, line.productID, line.name, line.qty, line.rate, line.discount, line.total); err != nil {
			return nil, err
		}
		if _, err = tx.Exec(`UPDATE products SET stock_qty=stock_qty-? WHERE id=?`, line.qty, line.productID); err != nil {
			return nil, err
		}
		if _, err = tx.Exec(`INSERT INTO stock_movements(product_id,movement_date,movement_type,quantity,reference,notes) VALUES(?,?,?,?,?,?)`, line.productID, invoiceDate, "Out", line.qty, invoiceNo, "POS sale"); err != nil {
			return nil, err
		}
	}
	if err = s.postSaleJournal(tx, mode, customerID, invoiceNo, invoiceDate, total); err != nil {
		return nil, fmt.Errorf("post sale accounting: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	s.recordAudit("create", "sales", invoiceID, "POS sale posted with editable line rates")
	return map[string]any{"id": invoiceID, "invoice_no": invoiceNo, "total": total}, nil
}

// postSaleJournal debits cash or the customer's account and credits sales revenue.
func (s *ERPService) postSaleJournal(tx *sql.Tx, mode string, customerID int64, invoiceNo, date string, total float64) error {
	if total <= 0 {
		return nil
	}
	var debitID, revenueID int64
	if mode == "Cash" {
		if err := tx.QueryRow(`SELECT id FROM accounts WHERE code='1300'`).Scan(&debitID); err != nil {
			return err
		}
	} else {
		if err := s.syncPartyAccount(tx, "customers", customerID); err != nil {
			return err
		}
		if err := tx.QueryRow(`SELECT account_id FROM customers WHERE id=?`, customerID).Scan(&debitID); err != nil {
			return err
		}
	}
	if err := tx.QueryRow(`SELECT id FROM accounts WHERE code='4100'`).Scan(&revenueID); err != nil {
		return err
	}
	res, err := tx.Exec(`INSERT INTO journal_entries(entry_no,entry_date,memo) VALUES(?,?,?)`, "SJ-"+invoiceNo, date, mode+" sale "+invoiceNo)
	if err != nil {
		return err
	}
	journalID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT INTO journal_lines(journal_id,account_id,debit,credit) VALUES(?,?,?,0),(?,?,0,?)`, journalID, debitID, total, journalID, revenueID, total); err != nil {
		return err
	}
	var cost float64
	if err = tx.QueryRow(`SELECT COALESCE(SUM(l.quantity*p.purchase_price),0) FROM sales_lines l JOIN sales_invoices i ON i.id=l.invoice_id JOIN products p ON p.id=l.product_id WHERE i.invoice_no=?`, invoiceNo).Scan(&cost); err != nil {
		return err
	}
	return postCost(tx, date, "Cost of sale "+invoiceNo, cost, false)
}

func floatValue(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case string:
		f, _ := strconv.ParseFloat(n, 64)
		return f
	default:
		return 0
	}
}
func nullableID(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}

func (s *ERPService) SaveRecord(module string, data map[string]any) (map[string]any, error) {
	if postedModules[module] {
		return nil, errors.New("posted documents cannot be changed here")
	}
	cfg, ok := moduleTables[module]
	if !ok {
		return nil, errors.New("unknown module")
	}
	id := intValue(data["id"])
	if module == "accounts" && id > 0 {
		var system int
		if e := s.db.QueryRow(`SELECT is_system FROM accounts WHERE id=?`, id).Scan(&system); e != nil {
			return nil, e
		}
		if system == 1 {
			return nil, errors.New("system and party ledger accounts cannot be edited here")
		}
	}
	action := "create"
	if id > 0 {
		action = "edit"
	}
	if e := s.require(module + "." + action); e != nil {
		return nil, e
	}
	cols := allowedColumns[module]
	fields := []string{}
	vals := []any{}
	for _, c := range cols {
		if v, yes := data[c]; yes {
			fields = append(fields, c)
			vals = append(vals, v)
		}
	}
	if len(fields) == 0 {
		return nil, errors.New("no editable fields supplied")
	}
	tx, e := s.db.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if id > 0 {
		sets := []string{}
		for _, c := range fields {
			sets = append(sets, c+"=?")
		}
		vals = append(vals, id)
		if _, e = tx.Exec("UPDATE "+cfg.table+" SET "+strings.Join(sets, ",")+" WHERE id=?", vals...); e != nil {
			return nil, e
		}
	} else {
		marks := make([]string, len(fields))
		for i := range marks {
			marks[i] = "?"
		}
		res, er := tx.Exec("INSERT INTO "+cfg.table+" ("+strings.Join(fields, ",")+") VALUES ("+strings.Join(marks, ",")+")", vals...)
		if er != nil {
			return nil, er
		}
		id, _ = res.LastInsertId()
	}
	if module == "customers" || module == "suppliers" {
		if e = s.syncPartyAccount(tx, module, id); e != nil {
			return nil, e
		}
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	s.recordAudit(action, module, id, "record saved")
	return map[string]any{"id": id}, nil
}
func (s *ERPService) syncPartyAccount(tx *sql.Tx, module string, id int64) error {
	table, kind, parentCode, accountType := "customers", "Customer", "1100", "Asset"
	if module == "suppliers" {
		table, kind, parentCode, accountType = "suppliers", "Supplier", "2100", "Liability"
	}
	var name string
	var opening float64
	var accountID sql.NullInt64
	if e := tx.QueryRow("SELECT name,opening_balance,account_id FROM "+table+" WHERE id=?", id).Scan(&name, &opening, &accountID); e != nil {
		return e
	}
	var parentID int64
	if e := tx.QueryRow(`SELECT id FROM accounts WHERE code=?`, parentCode).Scan(&parentID); e != nil {
		return e
	}
	if accountID.Valid {
		_, e := tx.Exec(`UPDATE accounts SET name=?,opening_balance=? WHERE id=?`, kind+" - "+name, opening, accountID.Int64)
		return e
	}
	code := fmt.Sprintf("%s-%06d", parentCode, id)
	res, e := tx.Exec(`INSERT INTO accounts(code,name,type,opening_balance,parent_id,party_type,party_id,is_system) VALUES(?,?,?,?,?,?,?,1)`, code, kind+" - "+name, accountType, opening, parentID, module, id)
	if e != nil {
		return e
	}
	aid, _ := res.LastInsertId()
	_, e = tx.Exec("UPDATE "+table+" SET account_id=? WHERE id=?", aid, id)
	return e
}
func (s *ERPService) DeleteRecord(module string, id int64) error {
	if postedModules[module] {
		return errors.New("posted documents cannot be changed here")
	}
	cfg, ok := moduleTables[module]
	if !ok {
		return errors.New("unknown module")
	}
	if e := s.require(module + ".delete"); e != nil {
		return e
	}
	if module == "accounts" {
		var system int
		if e := s.db.QueryRow(`SELECT is_system FROM accounts WHERE id=?`, id).Scan(&system); e != nil {
			return e
		}
		if system == 1 {
			return errors.New("system and party ledger accounts cannot be deleted")
		}
	}
	if module == "customers" || module == "suppliers" {
		invoiceTable, partyColumn, partyTable := "sales_invoices", "customer_id", "customers"
		if module == "suppliers" {
			invoiceTable, partyColumn, partyTable = "purchase_invoices", "supplier_id", "suppliers"
		}
		var count int
		if e := s.db.QueryRow("SELECT COUNT(*) FROM "+invoiceTable+" WHERE "+partyColumn+"=?", id).Scan(&count); e != nil {
			return e
		}
		if count > 0 {
			return errors.New("party has linked invoices and cannot be deleted")
		}
		tx, e := s.db.Begin()
		if e != nil {
			return e
		}
		defer tx.Rollback()
		var accountID sql.NullInt64
		if e = tx.QueryRow("SELECT account_id FROM "+partyTable+" WHERE id=?", id).Scan(&accountID); e != nil {
			return e
		}
		if _, e = tx.Exec("DELETE FROM "+partyTable+" WHERE id=?", id); e != nil {
			return e
		}
		if accountID.Valid {
			var lines int
			if e = tx.QueryRow(`SELECT COUNT(*) FROM journal_lines WHERE account_id=?`, accountID.Int64).Scan(&lines); e != nil {
				return e
			}
			if lines > 0 {
				return errors.New("party ledger has journal activity and cannot be deleted")
			}
			if _, e = tx.Exec(`DELETE FROM accounts WHERE id=?`, accountID.Int64); e != nil {
				return e
			}
		}
		if e = tx.Commit(); e != nil {
			return e
		}
		s.recordAudit("delete", module, id, "party and linked ledger deleted")
		return nil
	}
	_, e := s.db.Exec("DELETE FROM "+cfg.table+" WHERE id=?", id)
	if e == nil {
		s.recordAudit("delete", module, id, "record deleted")
	}
	return e
}
func (s *ERPService) Dashboard() (map[string]any, error) {
	if e := s.require("dashboard.view"); e != nil {
		return nil, e
	}
	out := map[string]any{}
	queries := map[string]string{"customers": "SELECT COUNT(*) FROM customers", "suppliers": "SELECT COUNT(*) FROM suppliers", "products": "SELECT COUNT(*) FROM products", "sales": "SELECT COALESCE(SUM(total),0) FROM sales_invoices WHERE strftime('%Y-%m',invoice_date)=strftime('%Y-%m','now')", "purchases": "SELECT COALESCE(SUM(total),0) FROM purchase_invoices WHERE strftime('%Y-%m',invoice_date)=strftime('%Y-%m','now')", "receivables": "SELECT COALESCE(SUM(total-paid),0) FROM sales_invoices", "payables": "SELECT COALESCE(SUM(total-paid),0) FROM purchase_invoices", "lowStock": "SELECT COUNT(*) FROM products WHERE stock_qty<=reorder_level"}
	for k, q := range queries {
		var v float64
		if e := s.db.QueryRow(q).Scan(&v); e != nil {
			return nil, e
		}
		out[k] = v
	}
	return out, nil
}

func (s *ERPService) ChangePassword(currentPassword, newPassword string) error {
	s.mu.RLock()
	id := s.userID
	s.mu.RUnlock()
	if id == 0 {
		return errors.New("authentication required")
	}
	if len(newPassword) < 10 {
		return errors.New("new password must be at least 10 characters")
	}
	var hash string
	if e := s.db.QueryRow(`SELECT password_hash FROM users WHERE id=?`, id).Scan(&hash); e != nil {
		return e
	}
	if !verifyPassword(currentPassword, hash) {
		return errors.New("current password is incorrect")
	}
	next, e := hashPassword(newPassword)
	if e != nil {
		return e
	}
	_, e = s.db.Exec(`UPDATE users SET password_hash=?,must_change_password=0,updated_at=CURRENT_TIMESTAMP WHERE id=?`, next, id)
	if e == nil {
		s.recordAudit("change_password", "users", id, "password changed")
	}
	return e
}

func (s *ERPService) ListUsers() ([]map[string]any, error) {
	if e := s.require("users.manage"); e != nil {
		return nil, e
	}
	rows, e := s.db.Query(`SELECT u.id,u.name,u.email,u.is_active,u.role_id,r.name AS role,u.last_login_at,u.created_at FROM users u JOIN roles r ON r.id=u.role_id ORDER BY u.name`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, roleID int64
		var name, email, role string
		var active int
		var last, created sql.NullString
		if e = rows.Scan(&id, &name, &email, &active, &roleID, &role, &last, &created); e != nil {
			return nil, e
		}
		out = append(out, map[string]any{"id": id, "name": name, "email": email, "is_active": active == 1, "role_id": roleID, "role": role, "last_login_at": last.String, "created_at": created.String})
	}
	return out, rows.Err()
}
func (s *ERPService) SaveUser(data map[string]any) (map[string]any, error) {
	if e := s.require("users.manage"); e != nil {
		return nil, e
	}
	id := intValue(data["id"])
	name := strings.TrimSpace(fmt.Sprint(data["name"]))
	email := strings.TrimSpace(fmt.Sprint(data["email"]))
	roleID := intValue(data["role_id"])
	if name == "" || email == "" || roleID == 0 {
		return nil, errors.New("name, email and role are required")
	}
	if s.require("roles.manage") != nil {
		var elevated int
		if e := s.db.QueryRow(`SELECT COUNT(*) FROM role_permissions rp JOIN permissions p ON p.id=rp.permission_id WHERE rp.role_id=? AND p.code IN ('users.manage','roles.manage')`, roleID).Scan(&elevated); e != nil {
			return nil, e
		}
		if elevated > 0 {
			return nil, errors.New("you cannot assign an administrative role without role-management permission")
		}
	}
	active := 1
	if v, ok := data["is_active"]; ok && v == false {
		active = 0
	}
	password := ""
	if value, ok := data["password"]; ok && value != nil {
		password = strings.TrimSpace(fmt.Sprint(value))
	}
	if id == 0 && len(password) < 10 {
		return nil, errors.New("password must be at least 10 characters")
	}
	if id > 0 {
		if password != "" {
			if len(password) < 10 {
				return nil, errors.New("password must be at least 10 characters")
			}
			h, e := hashPassword(password)
			if e != nil {
				return nil, e
			}
			_, e = s.db.Exec(`UPDATE users SET name=?,email=?,role_id=?,is_active=?,password_hash=?,must_change_password=0,updated_at=CURRENT_TIMESTAMP WHERE id=?`, name, email, roleID, active, h, id)
			if e != nil {
				return nil, e
			}
		} else {
			_, e := s.db.Exec(`UPDATE users SET name=?,email=?,role_id=?,is_active=?,updated_at=CURRENT_TIMESTAMP WHERE id=?`, name, email, roleID, active, id)
			if e != nil {
				return nil, e
			}
		}
	} else {
		h, e := hashPassword(password)
		if e != nil {
			return nil, e
		}
		res, e := s.db.Exec(`INSERT INTO users(name,email,password_hash,role_id,is_active) VALUES(?,?,?,?,?)`, name, email, h, roleID, active)
		if e != nil {
			return nil, e
		}
		id, _ = res.LastInsertId()
	}
	s.recordAudit("save", "users", id, "user account saved")
	return map[string]any{"id": id}, nil
}
func (s *ERPService) DeleteUser(id int64) error {
	if e := s.require("users.manage"); e != nil {
		return e
	}
	s.mu.RLock()
	current := s.userID
	s.mu.RUnlock()
	if id == current {
		return errors.New("you cannot delete your own signed-in account")
	}
	_, e := s.db.Exec(`UPDATE users SET is_active=0,updated_at=CURRENT_TIMESTAMP WHERE id=?`, id)
	if e == nil {
		s.recordAudit("deactivate", "users", id, "user deactivated")
	}
	return e
}
func (s *ERPService) ListUserRoles() ([]map[string]any, error) {
	if e := s.require("users.manage"); e != nil {
		return nil, e
	}
	query := `SELECT id,name,description,is_system FROM roles ORDER BY name`
	if s.require("roles.manage") != nil {
		query = `SELECT r.id,r.name,r.description,r.is_system FROM roles r WHERE r.id NOT IN (SELECT rp.role_id FROM role_permissions rp JOIN permissions p ON p.id=rp.permission_id WHERE p.code IN ('users.manage','roles.manage')) ORDER BY r.name`
	}
	rows, e := s.db.Query(query)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var name, desc string
		var sys int
		if e = rows.Scan(&id, &name, &desc, &sys); e != nil {
			return nil, e
		}
		out = append(out, map[string]any{"id": id, "name": name, "description": desc, "is_system": sys == 1})
	}
	return out, rows.Err()
}

func (s *ERPService) ListRoles() ([]map[string]any, error) {
	if e := s.require("roles.manage"); e != nil {
		return nil, e
	}
	rows, e := s.db.Query(`SELECT id,name,description,is_system FROM roles ORDER BY name`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var name, desc string
		var sys int
		if e = rows.Scan(&id, &name, &desc, &sys); e != nil {
			return nil, e
		}
		out = append(out, map[string]any{"id": id, "name": name, "description": desc, "is_system": sys == 1})
	}
	return out, rows.Err()
}
func (s *ERPService) ListPermissions() ([]map[string]any, error) {
	if e := s.require("roles.manage"); e != nil {
		return nil, e
	}
	rows, e := s.db.Query(`SELECT id,code,module,action,description FROM permissions ORDER BY module,action`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var code, module, action, desc string
		if e = rows.Scan(&id, &code, &module, &action, &desc); e != nil {
			return nil, e
		}
		out = append(out, map[string]any{"id": id, "code": code, "module": module, "action": action, "description": desc})
	}
	return out, rows.Err()
}
func (s *ERPService) GetRolePermissions(roleID int64) ([]string, error) {
	if e := s.require("roles.manage"); e != nil {
		return nil, e
	}
	rows, e := s.db.Query(`SELECT p.code FROM permissions p JOIN role_permissions rp ON rp.permission_id=p.id WHERE rp.role_id=? ORDER BY p.code`, roleID)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var code string
		if e = rows.Scan(&code); e != nil {
			return nil, e
		}
		out = append(out, code)
	}
	return out, rows.Err()
}
func (s *ERPService) SaveRole(data map[string]any, permissionCodes []string) (map[string]any, error) {
	if e := s.require("roles.manage"); e != nil {
		return nil, e
	}
	id := intValue(data["id"])
	name := strings.TrimSpace(fmt.Sprint(data["name"]))
	desc := strings.TrimSpace(fmt.Sprint(data["description"]))
	if name == "" {
		return nil, errors.New("role name is required")
	}
	tx, e := s.db.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if id == 0 {
		res, er := tx.Exec(`INSERT INTO roles(name,description) VALUES(?,?)`, name, desc)
		if er != nil {
			return nil, er
		}
		id, _ = res.LastInsertId()
	} else {
		var sys int
		if er := tx.QueryRow(`SELECT is_system FROM roles WHERE id=?`, id).Scan(&sys); er != nil {
			return nil, er
		}
		if sys == 1 && name != "Super Admin" {
			return nil, errors.New("system role cannot be renamed")
		}
		if _, e = tx.Exec(`UPDATE roles SET name=?,description=? WHERE id=?`, name, desc, id); e != nil {
			return nil, e
		}
		if sys == 1 {
			return nil, errors.New("Super Admin permissions are fixed")
		}
		if _, e = tx.Exec(`DELETE FROM role_permissions WHERE role_id=?`, id); e != nil {
			return nil, e
		}
	}
	for _, code := range permissionCodes {
		if _, e = tx.Exec(`INSERT OR IGNORE INTO role_permissions(role_id,permission_id) SELECT ?,id FROM permissions WHERE code=?`, id, code); e != nil {
			return nil, e
		}
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	s.recordAudit("save", "roles", id, "role and permissions saved")
	return map[string]any{"id": id}, nil
}
func (s *ERPService) DeleteRole(id int64) error {
	if e := s.require("roles.manage"); e != nil {
		return e
	}
	var sys, count int
	if e := s.db.QueryRow(`SELECT is_system FROM roles WHERE id=?`, id).Scan(&sys); e != nil {
		return e
	}
	if sys == 1 {
		return errors.New("system role cannot be deleted")
	}
	if e := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE role_id=?`, id).Scan(&count); e != nil {
		return e
	}
	if count > 0 {
		return errors.New("role is assigned to users")
	}
	_, e := s.db.Exec(`DELETE FROM roles WHERE id=?`, id)
	if e == nil {
		s.recordAudit("delete", "roles", id, "role deleted")
	}
	return e
}

func (s *ERPService) DatabaseLocation() string { return s.dbPath }
func (s *ERPService) CreateBackup() (string, error) {
	if e := s.require("dashboard.view"); e != nil {
		return "", e
	}
	dir := filepath.Join(filepath.Dir(s.dbPath), "Backups")
	if e := os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	name := filepath.Join(dir, "erp-backup-"+time.Now().Format("20060102-150405")+".db")
	if _, e := s.db.Exec("VACUUM INTO ?", name); e != nil {
		return "", e
	}
	return name, nil
}

func (s *ERPService) Today() string { return time.Now().Format("2006-01-02") }
func (s *ERPService) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}
func (s *ERPService) Health() string {
	if s.db == nil {
		return "Database unavailable"
	}
	if e := s.db.Ping(); e != nil {
		return fmt.Sprint("Database error: ", e)
	}
	return "Connected"
}
func (s *ERPService) DatabaseVersion() string { return "MyERP SQLite schema v2" }
func (s *ERPService) PermissionCatalog() []string {
	rows, e := s.db.Query(`SELECT code FROM permissions ORDER BY code`)
	if e != nil {
		return nil
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var p string
		if rows.Scan(&p) == nil {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// Cloud backup methods exposed to the Wails frontend.
func (s *ERPService) CloudBackupStatus() (CloudBackupStatus, error) { return s.cloud.Status() }
func (s *ERPService) ConfigureGoogleDrive(clientID, clientSecret string) error {
	if err := s.require("dashboard.view"); err != nil {
		return err
	}
	return s.cloud.ConfigureGoogle(clientID, clientSecret)
}
func (s *ERPService) ConnectGoogleDrive() (string, error) {
	if err := s.require("dashboard.view"); err != nil {
		return "", err
	}
	return s.cloud.ConnectGoogle()
}
func (s *ERPService) DisconnectGoogleDrive() error {
	if err := s.require("dashboard.view"); err != nil {
		return err
	}
	return s.cloud.DisconnectGoogle()
}
func (s *ERPService) SetCloudBackupRecoveryPassword(password string) error {
	if err := s.require("dashboard.view"); err != nil {
		return err
	}
	return s.cloud.SetBackupRecoveryPassword(password)
}
func (s *ERPService) SetCloudBackupSchedule(hours int, enabled bool) error {
	if err := s.require("dashboard.view"); err != nil {
		return err
	}
	if err := s.cloud.SetBackupSchedule(hours); err != nil {
		return err
	}
	return s.cloud.SetBackupScheduleEnabled(enabled)
}
func (s *ERPService) CreateCloudBackup() (string, error)       { return s.cloud.CreateCloudBackup() }
func (s *ERPService) ListCloudBackups() ([]DriveBackup, error) { return s.cloud.ListCloudBackups() }
func (s *ERPService) RestoreCloudBackup(fileID, password string) error {
	return s.cloud.RestoreCloudBackup(fileID, password)
}
