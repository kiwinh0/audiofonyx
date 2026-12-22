package library

import (
	"strings"
	"testing"
)

func TestMembershipUsesUncorrelatedAlbumAndArtistQueries(t *testing.T) {
	store, _ := openTestDB(t)
	for name, query := range map[string]string{"albums": membershipAlbumsSQL, "artists": membershipArtistsSQL} {
		t.Run(name, func(t *testing.T) {
			rows, err := store.db.QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+query)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			for rows.Next() {
				var id, parent, unused int
				var detail string
				if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
					t.Fatal(err)
				}
				if strings.Contains(detail, "CORRELATED") {
					t.Fatalf("membership must not scan active tracks per catalog row: %s", detail)
				}
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
