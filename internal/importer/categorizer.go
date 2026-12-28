package importer

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
)

// CategoryRule defines a rule for auto-categorization
type CategoryRule struct {
	ID            int64
	Pattern       string
	MatchType     string // "contains", "exact", "regex"
	CategoryID    int64
	SubcategoryID *int64
	Priority      int
}

// Categorizer applies rules to categorize transactions
type Categorizer struct {
	db    *sql.DB
	rules []CategoryRule
}

// NewCategorizer creates a categorizer with rules from the database
func NewCategorizer(db *sql.DB) (*Categorizer, error) {
	c := &Categorizer{db: db}
	if err := c.loadRules(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Categorizer) loadRules() error {
	rows, err := c.db.Query(`
		SELECT id, pattern, match_type, category_id, subcategory_id, priority
		FROM categorization_rules
		ORDER BY priority DESC, id
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	c.rules = nil
	for rows.Next() {
		var r CategoryRule
		var subID sql.NullInt64
		err := rows.Scan(&r.ID, &r.Pattern, &r.MatchType, &r.CategoryID, &subID, &r.Priority)
		if err != nil {
			return err
		}
		if subID.Valid {
			r.SubcategoryID = &subID.Int64
		}
		c.rules = append(c.rules, r)
	}

	return nil
}

// Categorize finds the best category for a transaction description
func (c *Categorizer) Categorize(description string) (categoryID *int64, subcategoryID *int64) {
	desc := strings.ToUpper(description)

	for _, rule := range c.rules {
		matched := false
		pattern := strings.ToUpper(rule.Pattern)

		switch rule.MatchType {
		case "exact":
			matched = desc == pattern
		case "contains":
			matched = strings.Contains(desc, pattern)
		case "regex":
			if re, err := regexp.Compile("(?i)" + rule.Pattern); err == nil {
				matched = re.MatchString(description)
			}
		default:
			matched = strings.Contains(desc, pattern)
		}

		if matched {
			catID := rule.CategoryID
			return &catID, rule.SubcategoryID
		}
	}

	return nil, nil
}

// AddRule adds a new categorization rule
func (c *Categorizer) AddRule(pattern, matchType string, categoryID int64, subcategoryID *int64, priority int) error {
	var subID interface{} = nil
	if subcategoryID != nil {
		subID = *subcategoryID
	}

	_, err := c.db.Exec(`
		INSERT INTO categorization_rules (pattern, match_type, category_id, subcategory_id, priority)
		VALUES (?, ?, ?, ?, ?)
	`, pattern, matchType, categoryID, subID, priority)

	if err != nil {
		return err
	}

	// Reload rules
	return c.loadRules()
}

// SuggestRules analyzes uncategorized transactions and suggests rules
func (c *Categorizer) SuggestRules(db *sql.DB) ([]string, error) {
	// Find common merchants without categories
	rows, err := db.Query(`
		SELECT description, COUNT(*) as cnt
		FROM transactions
		WHERE category_id IS NULL
		GROUP BY description
		HAVING cnt >= 2
		ORDER BY cnt DESC
		LIMIT 20
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var suggestions []string
	for rows.Next() {
		var desc string
		var cnt int
		if err := rows.Scan(&desc, &cnt); err != nil {
			continue
		}
		suggestions = append(suggestions,
			fmt.Sprintf("'%s' appears %d times - consider adding a rule", desc, cnt))
	}

	return suggestions, nil
}

// Common merchant patterns for initial setup
var DefaultRules = []struct {
	Pattern    string
	MatchType  string
	Category   string
}{
	// Groceries
	{"WALMART", "contains", "Groceries"},
	{"KROGER", "contains", "Groceries"},
	{"COSTCO", "contains", "Groceries"},
	{"ALDI", "contains", "Groceries"},
	{"PUBLIX", "contains", "Groceries"},
	{"WHOLE FOODS", "contains", "Groceries"},
	{"TRADER JOE", "contains", "Groceries"},
	{"SAFEWAY", "contains", "Groceries"},
	{"FOOD LION", "contains", "Groceries"},
	{"GIANT", "contains", "Groceries"},

	// Dining
	{"DOORDASH", "contains", "Dining Out"},
	{"UBER EATS", "contains", "Dining Out"},
	{"GRUBHUB", "contains", "Dining Out"},
	{"MCDONALD", "contains", "Dining Out"},
	{"STARBUCKS", "contains", "Dining Out"},
	{"CHIPOTLE", "contains", "Dining Out"},
	{"CHICK-FIL-A", "contains", "Dining Out"},
	{"PANERA", "contains", "Dining Out"},
	{"DUNKIN", "contains", "Dining Out"},
	{"TACO BELL", "contains", "Dining Out"},
	{"WENDY", "contains", "Dining Out"},
	{"SUBWAY", "contains", "Dining Out"},

	// Shopping
	{"AMAZON", "contains", "Shopping"},
	{"TARGET", "contains", "Shopping"},
	{"BEST BUY", "contains", "Shopping"},
	{"HOME DEPOT", "contains", "Shopping"},
	{"LOWES", "contains", "Shopping"},
	{"IKEA", "contains", "Shopping"},
	{"ETSY", "contains", "Shopping"},
	{"EBAY", "contains", "Shopping"},

	// Transportation
	{"SHELL", "contains", "Transportation"},
	{"EXXON", "contains", "Transportation"},
	{"CHEVRON", "contains", "Transportation"},
	{"BP ", "contains", "Transportation"},
	{"SPEEDWAY", "contains", "Transportation"},
	{"UBER ", "contains", "Transportation"},
	{"LYFT", "contains", "Transportation"},
	{"PARKING", "contains", "Transportation"},

	// Bills & Utilities
	{"ELECTRIC", "contains", "Bills"},
	{"WATER BILL", "contains", "Bills"},
	{"GAS BILL", "contains", "Bills"},
	{"INTERNET", "contains", "Bills"},
	{"COMCAST", "contains", "Bills"},
	{"SPECTRUM", "contains", "Bills"},
	{"AT&T", "contains", "Bills"},
	{"VERIZON", "contains", "Bills"},
	{"T-MOBILE", "contains", "Bills"},

	// Subscriptions
	{"NETFLIX", "contains", "Subscriptions"},
	{"SPOTIFY", "contains", "Subscriptions"},
	{"HULU", "contains", "Subscriptions"},
	{"DISNEY+", "contains", "Subscriptions"},
	{"APPLE.COM/BILL", "contains", "Subscriptions"},
	{"YOUTUBE", "contains", "Subscriptions"},
	{"HBO", "contains", "Subscriptions"},
	{"AMAZON PRIME", "contains", "Subscriptions"},

	// Entertainment
	{"STEAM", "contains", "Entertainment"},
	{"PLAYSTATION", "contains", "Entertainment"},
	{"XBOX", "contains", "Entertainment"},
	{"NINTENDO", "contains", "Entertainment"},
	{"AMC", "contains", "Entertainment"},
	{"REGAL", "contains", "Entertainment"},
	{"CINEMARK", "contains", "Entertainment"},

	// Healthcare
	{"CVS", "contains", "Healthcare"},
	{"WALGREENS", "contains", "Healthcare"},
	{"PHARMACY", "contains", "Healthcare"},
	{"DOCTOR", "contains", "Healthcare"},
	{"MEDICAL", "contains", "Healthcare"},
	{"HOSPITAL", "contains", "Healthcare"},
	{"URGENT CARE", "contains", "Healthcare"},
	{"DENTAL", "contains", "Healthcare"},

	// Insurance
	{"GEICO", "contains", "Transportation"},
	{"STATE FARM", "contains", "Transportation"},
	{"PROGRESSIVE", "contains", "Transportation"},
	{"ALLSTATE", "contains", "Transportation"},

	// Transfers (to be ignored or marked)
	{"TRANSFER", "contains", "Transfer"},
	{"ZELLE", "contains", "Transfer"},
	{"VENMO", "contains", "Transfer"},
	{"PAYPAL", "contains", "Transfer"},
	{"CASH APP", "contains", "Transfer"},
}

