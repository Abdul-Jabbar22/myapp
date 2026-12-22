package erp

import (
	"myerp/internal/platform"

	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"regexp"
)

// SaleReceipt returns the data printed on a sales receipt.
func (s *ERPService) SaleReceipt(invoiceNo string) (map[string]any, error) {
	if err := s.require("sales.view"); err != nil {
		return nil, err
	}
	var date, party string
	var paid, total float64
	err := s.db.QueryRow(`SELECT i.invoice_date,COALESCE(c.name,'Walk-in customer'),i.paid,i.total FROM sales_invoices i LEFT JOIN customers c ON c.id=i.customer_id WHERE i.invoice_no=?`, invoiceNo).Scan(&date, &party, &paid, &total)
	if err != nil {
		return nil, errors.New("invoice not found")
	}
	rows, err := s.db.Query(`SELECT l.product_name,l.quantity,l.unit_rate,l.discount,l.line_total FROM sales_lines l JOIN sales_invoices i ON i.id=l.invoice_id WHERE i.invoice_no=? ORDER BY l.id`, invoiceNo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lines := []map[string]any{}
	for rows.Next() {
		var name string
		var qty, rate, discount, amount float64
		if err = rows.Scan(&name, &qty, &rate, &discount, &amount); err != nil {
			return nil, err
		}
		lines = append(lines, map[string]any{"name": name, "quantity": qty, "rate": rate, "discount": discount, "amount": amount})
	}
	mode := "Credit"
	if paid > 0 {
		mode = "Cash"
	}
	return map[string]any{"number": invoiceNo, "date": date, "party": party, "mode": mode, "total": total, "lines": lines}, rows.Err()
}

var unsafeFileChars = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// SaveReceiptPDF writes a receipt to the user's Documents folder and opens it.
func (s *ERPService) SaveReceiptPDF(number, data string) (string, error) {
	if s.CurrentUser() == nil {
		return "", errors.New("authentication required; please sign in")
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "Documents", "MyERP Receipts")
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, unsafeFileChars.ReplaceAllString(number, "_")+".pdf")
	if err = os.WriteFile(path, raw, 0o644); err != nil {
		return "", err
	}
	// The file is saved even if no PDF viewer can be started.
	_ = platform.OpenFile(path)
	return path, nil
}
