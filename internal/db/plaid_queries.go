package db

import (
	"database/sql"
	"time"
)

// PlaidItem represents a linked Plaid institution
type PlaidItem struct {
	ID                   int64
	ItemID               string
	AccessTokenEncrypted string
	InstitutionID        *string
	InstitutionName      *string
	SyncCursor           *string
	Status               string
	ErrorCode            *string
	ErrorMessage         *string
	ConsentExpiration    *time.Time
	LastSynced           *time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// PlaidAccountLink maps a Plaid account to a local account
type PlaidAccountLink struct {
	ID               int64
	PlaidItemID      int64
	PlaidAccountID   string
	LocalAccountID   *int64
	AccountName      *string
	AccountType      *string
	AccountSubtype   *string
	Mask             *string
	CurrentBalance   *float64
	AvailableBalance *float64
	IsActive         bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// PlaidAccountLinkWithInfo includes item info for display
type PlaidAccountLinkWithInfo struct {
	PlaidAccountLink
	InstitutionName  string
	LocalAccountName *string
}

// SavePlaidItem saves a new Plaid item to the database
func SavePlaidItem(item *PlaidItem) error {
	result, err := DB.Exec(`
		INSERT INTO plaid_items (
			item_id, access_token_encrypted, institution_id, institution_name,
			sync_cursor, status, error_code, error_message, consent_expiration,
			last_synced, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`, item.ItemID, item.AccessTokenEncrypted, item.InstitutionID, item.InstitutionName,
		item.SyncCursor, item.Status, item.ErrorCode, item.ErrorMessage,
		item.ConsentExpiration, item.LastSynced)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	item.ID = id
	return nil
}

// GetPlaidItems returns all Plaid items
func GetPlaidItems() ([]PlaidItem, error) {
	rows, err := DB.Query(`
		SELECT id, item_id, access_token_encrypted, institution_id, institution_name,
			sync_cursor, status, error_code, error_message, consent_expiration,
			last_synced, created_at, updated_at
		FROM plaid_items
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []PlaidItem
	for rows.Next() {
		var item PlaidItem
		var instID, instName, cursor, errCode, errMsg sql.NullString
		var consent, synced sql.NullTime

		err := rows.Scan(&item.ID, &item.ItemID, &item.AccessTokenEncrypted,
			&instID, &instName, &cursor, &item.Status, &errCode, &errMsg,
			&consent, &synced, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			return nil, err
		}

		if instID.Valid {
			item.InstitutionID = &instID.String
		}
		if instName.Valid {
			item.InstitutionName = &instName.String
		}
		if cursor.Valid {
			item.SyncCursor = &cursor.String
		}
		if errCode.Valid {
			item.ErrorCode = &errCode.String
		}
		if errMsg.Valid {
			item.ErrorMessage = &errMsg.String
		}
		if consent.Valid {
			item.ConsentExpiration = &consent.Time
		}
		if synced.Valid {
			item.LastSynced = &synced.Time
		}

		items = append(items, item)
	}
	return items, nil
}

// GetPlaidItemByID returns a Plaid item by ID
func GetPlaidItemByID(id int64) (*PlaidItem, error) {
	var item PlaidItem
	var instID, instName, cursor, errCode, errMsg sql.NullString
	var consent, synced sql.NullTime

	err := DB.QueryRow(`
		SELECT id, item_id, access_token_encrypted, institution_id, institution_name,
			sync_cursor, status, error_code, error_message, consent_expiration,
			last_synced, created_at, updated_at
		FROM plaid_items
		WHERE id = ?
	`, id).Scan(&item.ID, &item.ItemID, &item.AccessTokenEncrypted,
		&instID, &instName, &cursor, &item.Status, &errCode, &errMsg,
		&consent, &synced, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}

	if instID.Valid {
		item.InstitutionID = &instID.String
	}
	if instName.Valid {
		item.InstitutionName = &instName.String
	}
	if cursor.Valid {
		item.SyncCursor = &cursor.String
	}
	if errCode.Valid {
		item.ErrorCode = &errCode.String
	}
	if errMsg.Valid {
		item.ErrorMessage = &errMsg.String
	}
	if consent.Valid {
		item.ConsentExpiration = &consent.Time
	}
	if synced.Valid {
		item.LastSynced = &synced.Time
	}

	return &item, nil
}

// GetPlaidItemByItemID returns a Plaid item by Plaid's item_id
func GetPlaidItemByItemID(itemID string) (*PlaidItem, error) {
	var item PlaidItem
	var instID, instName, cursor, errCode, errMsg sql.NullString
	var consent, synced sql.NullTime

	err := DB.QueryRow(`
		SELECT id, item_id, access_token_encrypted, institution_id, institution_name,
			sync_cursor, status, error_code, error_message, consent_expiration,
			last_synced, created_at, updated_at
		FROM plaid_items
		WHERE item_id = ?
	`, itemID).Scan(&item.ID, &item.ItemID, &item.AccessTokenEncrypted,
		&instID, &instName, &cursor, &item.Status, &errCode, &errMsg,
		&consent, &synced, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}

	if instID.Valid {
		item.InstitutionID = &instID.String
	}
	if instName.Valid {
		item.InstitutionName = &instName.String
	}
	if cursor.Valid {
		item.SyncCursor = &cursor.String
	}
	if errCode.Valid {
		item.ErrorCode = &errCode.String
	}
	if errMsg.Valid {
		item.ErrorMessage = &errMsg.String
	}
	if consent.Valid {
		item.ConsentExpiration = &consent.Time
	}
	if synced.Valid {
		item.LastSynced = &synced.Time
	}

	return &item, nil
}

// UpdateSyncCursor updates the sync cursor for a Plaid item
func UpdateSyncCursor(itemID int64, cursor string) error {
	_, err := DB.Exec(`
		UPDATE plaid_items
		SET sync_cursor = ?, last_synced = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, cursor, itemID)
	return err
}

// UpdatePlaidItemStatus updates the status of a Plaid item
func UpdatePlaidItemStatus(itemID int64, status string, errorCode, errorMessage *string) error {
	_, err := DB.Exec(`
		UPDATE plaid_items
		SET status = ?, error_code = ?, error_message = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, status, errorCode, errorMessage, itemID)
	return err
}

// DeletePlaidItem removes a Plaid item and its account links
func DeletePlaidItem(itemID int64) error {
	_, err := DB.Exec("DELETE FROM plaid_items WHERE id = ?", itemID)
	return err
}

// SavePlaidAccountLink saves a Plaid account link
func SavePlaidAccountLink(link *PlaidAccountLink) error {
	result, err := DB.Exec(`
		INSERT INTO plaid_account_links (
			plaid_item_id, plaid_account_id, local_account_id, account_name,
			account_type, account_subtype, mask, current_balance, available_balance,
			is_active, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT(plaid_item_id, plaid_account_id) DO UPDATE SET
			account_name = excluded.account_name,
			current_balance = excluded.current_balance,
			available_balance = excluded.available_balance,
			updated_at = CURRENT_TIMESTAMP
	`, link.PlaidItemID, link.PlaidAccountID, link.LocalAccountID, link.AccountName,
		link.AccountType, link.AccountSubtype, link.Mask, link.CurrentBalance,
		link.AvailableBalance, link.IsActive)
	if err != nil {
		return err
	}

	if link.ID == 0 {
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		link.ID = id
	}
	return nil
}

// GetPlaidAccountLinks returns account links for a Plaid item
func GetPlaidAccountLinks(itemID int64) ([]PlaidAccountLink, error) {
	rows, err := DB.Query(`
		SELECT id, plaid_item_id, plaid_account_id, local_account_id, account_name,
			account_type, account_subtype, mask, current_balance, available_balance,
			is_active, created_at, updated_at
		FROM plaid_account_links
		WHERE plaid_item_id = ?
		ORDER BY account_name
	`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanAccountLinks(rows)
}

// GetAllPlaidAccountLinks returns all account links with item info
func GetAllPlaidAccountLinks() ([]PlaidAccountLinkWithInfo, error) {
	rows, err := DB.Query(`
		SELECT pal.id, pal.plaid_item_id, pal.plaid_account_id, pal.local_account_id,
			pal.account_name, pal.account_type, pal.account_subtype, pal.mask,
			pal.current_balance, pal.available_balance, pal.is_active,
			pal.created_at, pal.updated_at,
			COALESCE(pi.institution_name, 'Unknown'),
			a.name as local_name
		FROM plaid_account_links pal
		JOIN plaid_items pi ON pal.plaid_item_id = pi.id
		LEFT JOIN accounts a ON pal.local_account_id = a.id
		ORDER BY pi.institution_name, pal.account_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []PlaidAccountLinkWithInfo
	for rows.Next() {
		var link PlaidAccountLinkWithInfo
		var localID sql.NullInt64
		var name, acctType, subtype, mask sql.NullString
		var current, available sql.NullFloat64
		var localName sql.NullString

		err := rows.Scan(&link.ID, &link.PlaidItemID, &link.PlaidAccountID, &localID,
			&name, &acctType, &subtype, &mask, &current, &available, &link.IsActive,
			&link.CreatedAt, &link.UpdatedAt, &link.InstitutionName, &localName)
		if err != nil {
			return nil, err
		}

		if localID.Valid {
			link.LocalAccountID = &localID.Int64
		}
		if name.Valid {
			link.AccountName = &name.String
		}
		if acctType.Valid {
			link.AccountType = &acctType.String
		}
		if subtype.Valid {
			link.AccountSubtype = &subtype.String
		}
		if mask.Valid {
			link.Mask = &mask.String
		}
		if current.Valid {
			link.CurrentBalance = &current.Float64
		}
		if available.Valid {
			link.AvailableBalance = &available.Float64
		}
		if localName.Valid {
			link.LocalAccountName = &localName.String
		}

		links = append(links, link)
	}
	return links, nil
}

// GetPlaidAccountLinkByPlaidID returns an account link by Plaid account ID
func GetPlaidAccountLinkByPlaidID(plaidAccountID string) (*PlaidAccountLink, error) {
	rows, err := DB.Query(`
		SELECT id, plaid_item_id, plaid_account_id, local_account_id, account_name,
			account_type, account_subtype, mask, current_balance, available_balance,
			is_active, created_at, updated_at
		FROM plaid_account_links
		WHERE plaid_account_id = ?
	`, plaidAccountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links, err := scanAccountLinks(rows)
	if err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return nil, sql.ErrNoRows
	}
	return &links[0], nil
}

// UpdatePlaidAccountLinkMapping updates the local account ID for a Plaid account
func UpdatePlaidAccountLinkMapping(linkID, localAccountID int64) error {
	_, err := DB.Exec(`
		UPDATE plaid_account_links
		SET local_account_id = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, localAccountID, linkID)
	return err
}

// UpdatePlaidAccountBalance updates the balance for a Plaid account link
func UpdatePlaidAccountBalance(plaidAccountID string, current, available float64) error {
	_, err := DB.Exec(`
		UPDATE plaid_account_links
		SET current_balance = ?, available_balance = ?, updated_at = CURRENT_TIMESTAMP
		WHERE plaid_account_id = ?
	`, current, available, plaidAccountID)
	return err
}

func scanAccountLinks(rows *sql.Rows) ([]PlaidAccountLink, error) {
	var links []PlaidAccountLink
	for rows.Next() {
		var link PlaidAccountLink
		var localID sql.NullInt64
		var name, acctType, subtype, mask sql.NullString
		var current, available sql.NullFloat64

		err := rows.Scan(&link.ID, &link.PlaidItemID, &link.PlaidAccountID, &localID,
			&name, &acctType, &subtype, &mask, &current, &available, &link.IsActive,
			&link.CreatedAt, &link.UpdatedAt)
		if err != nil {
			return nil, err
		}

		if localID.Valid {
			link.LocalAccountID = &localID.Int64
		}
		if name.Valid {
			link.AccountName = &name.String
		}
		if acctType.Valid {
			link.AccountType = &acctType.String
		}
		if subtype.Valid {
			link.AccountSubtype = &subtype.String
		}
		if mask.Valid {
			link.Mask = &mask.String
		}
		if current.Valid {
			link.CurrentBalance = &current.Float64
		}
		if available.Valid {
			link.AvailableBalance = &available.Float64
		}

		links = append(links, link)
	}
	return links, nil
}

// InsertPlaidTransaction inserts a transaction from Plaid
func InsertPlaidTransaction(accountID int64, date, description string, amount float64, merchant *string, categoryID *int64, plaidID string) error {
	_, err := DB.Exec(`
		INSERT INTO transactions (account_id, date, description, amount, merchant, category_id, plaid_id)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING
	`, accountID, date, description, amount, merchant, categoryID, plaidID)
	return err
}

// UpdatePlaidTransaction updates an existing Plaid transaction
func UpdatePlaidTransaction(plaidID string, date, description string, amount float64, merchant *string, categoryID *int64) error {
	_, err := DB.Exec(`
		UPDATE transactions
		SET date = ?, description = ?, amount = ?, merchant = ?, category_id = COALESCE(category_id, ?), updated_at = CURRENT_TIMESTAMP
		WHERE plaid_id = ?
	`, date, description, amount, merchant, categoryID, plaidID)
	return err
}

// DeletePlaidTransaction removes a transaction by Plaid ID
func DeletePlaidTransaction(plaidID string) error {
	_, err := DB.Exec("DELETE FROM transactions WHERE plaid_id = ?", plaidID)
	return err
}

// TransactionExistsByPlaidID checks if a transaction exists by Plaid ID
func TransactionExistsByPlaidID(plaidID string) (bool, error) {
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM transactions WHERE plaid_id = ?", plaidID).Scan(&count)
	return count > 0, err
}

// UpdateAccountBalance updates the balance for a local account
func UpdateAccountBalance(accountID int64, balance float64) error {
	_, err := DB.Exec(`
		UPDATE accounts
		SET balance = ?, last_synced = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, balance, accountID)
	return err
}
