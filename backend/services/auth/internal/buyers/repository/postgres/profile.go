package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"vibe_market/backend/pkg/database"

	authContract "vibe_market/backend/contracts/auth"
)

func (r *BuyerRepoPostgres) SelectProfiles(ctx context.Context, buyerIDs []int64) ([]authContract.BuyerProfile, error) {
	dbCtx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	if len(buyerIDs) == 0 {
		return []authContract.BuyerProfile{}, nil
	}

	placeholders := make([]string, len(buyerIDs))
	args := make([]any, len(buyerIDs))
	for i, buyerID := range buyerIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = buyerID
	}

	query := fmt.Sprintf(`SELECT user_id, name, surname, patronymic, avatar_url
		FROM auth.buyer
		WHERE user_id IN (%s)
		ORDER BY user_id`, strings.Join(placeholders, ", "))
	rows, err := r.db.QueryContext(dbCtx, query, args...)
	if err != nil {
		return nil, err
	}

	profiles := make([]authContract.BuyerProfile, 0, len(buyerIDs))
	for rows.Next() {
		var profile authContract.BuyerProfile
		var surname, patronymic, avatarURL sql.NullString
		if err := rows.Scan(&profile.BuyerID, &profile.Name, &surname, &patronymic, &avatarURL); err != nil {
			rows.Close()
			return nil, err
		}
		profile.Surname = nullableString(surname)
		profile.Patronymic = nullableString(patronymic)
		profile.AvatarURL = nullableString(avatarURL)
		profiles = append(profiles, profile)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return profiles, nil
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}
