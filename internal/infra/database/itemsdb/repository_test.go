package itemsdb

import (
	"testing"

	"project/internal/domain/items"
	"project/pkg"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestMapSpecs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]string
	}{
		{
			name:  "valid single spec",
			input: "dpi:1600",
			expected: map[string]string{
				"dpi": "1600",
			},
		},
		{
			name:  "valid multiple specs",
			input: "dpi:1600;connection:wireless;battery:AA",
			expected: map[string]string{
				"dpi":        "1600",
				"connection": "wireless",
				"battery":    "AA",
			},
		},
		{
			name:  "specs with trailing semicolon",
			input: "dpi:1600;connection:wireless;",
			expected: map[string]string{
				"dpi":        "1600",
				"connection": "wireless",
			},
		},
		{
			name:     "empty string",
			input:    "",
			expected: map[string]string{},
		},
		{
			name:  "spec without colon (skipped)",
			input: "dpi:1600;invalidspec;connection:wireless",
			expected: map[string]string{
				"dpi":        "1600",
				"connection": "wireless",
			},
		},
		{
			name:  "spec with empty value",
			input: "dpi:;connection:wireless",
			expected: map[string]string{
				"dpi":        "",
				"connection": "wireless",
			},
		},
		{
			name:  "spec with empty key",
			input: ":1600;connection:wireless",
			expected: map[string]string{
				"":           "1600",
				"connection": "wireless",
			},
		},
		{
			name:     "only semicolons",
			input:    ";;;",
			expected: map[string]string{},
		},
		{
			name:  "specs with spaces",
			input: "dpi:1600;connection: wireless ;battery:AA",
			expected: map[string]string{
				"dpi":        "1600",
				"connection": " wireless ",
				"battery":    "AA",
			},
		},
	}

	// Create a mock logger (you can use a real one or a no-op logger)
	logger := pkg.NewLogger()
	repo := &ItemRepository{log: logger}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := repo.mapSpecs(tt.input)

			if len(got) != len(tt.expected) {
				t.Errorf("got %d specs, expected %d. got=%v, expected=%v",
					len(got), len(tt.expected), got, tt.expected)
				return
			}

			for key, expectedVal := range tt.expected {
				gotVal, exists := got[key]
				if !exists {
					t.Errorf("missing key %q in result", key)
					continue
				}
				if gotVal != expectedVal {
					t.Errorf("for key %q: got=%q, expected=%q", key, gotVal, expectedVal)
				}
			}

			for key := range got {
				if _, exists := tt.expected[key]; !exists {
					t.Errorf("unexpected key %q in result with value %q", key, got[key])
				}
			}
		})
	}
}

func TestMapResults(t *testing.T) {
	tests := []struct {
		name     string
		mockRows []struct {
			id             string
			name           string
			description    string
			price          float32
			rating         float32
			imgURL         string
			specifications string
		}
		expected    []items.Item
		expectError bool
	}{
		{
			name: "single item with specs",
			mockRows: []struct {
				id             string
				name           string
				description    string
				price          float32
				rating         float32
				imgURL         string
				specifications string
			}{
				{
					id:             "1",
					name:           "Wireless Mouse",
					description:    "Ergonomic mouse",
					price:          29.99,
					rating:         4.5,
					imgURL:         "https://example.com/mouse.jpg",
					specifications: "dpi:1600;connection:wireless;battery:AA",
				},
			},
			expected: []items.Item{
				{
					ID:          "1",
					Name:        "Wireless Mouse",
					Description: "Ergonomic mouse",
					Price:       29.99,
					Rating:      4.5,
					ImgURL:      "https://example.com/mouse.jpg",
					Specifications: map[string]string{
						"dpi":        "1600",
						"connection": "wireless",
						"battery":    "AA",
					},
				},
			},
			expectError: false,
		},
		{
			name: "multiple items",
			mockRows: []struct {
				id             string
				name           string
				description    string
				price          float32
				rating         float32
				imgURL         string
				specifications string
			}{
				{
					id:             "1",
					name:           "Mouse",
					description:    "A mouse",
					price:          29.99,
					rating:         4.5,
					imgURL:         "https://example.com/mouse.jpg",
					specifications: "dpi:1600",
				},
				{
					id:             "2",
					name:           "Keyboard",
					description:    "A keyboard",
					price:          89.99,
					rating:         4.7,
					imgURL:         "https://example.com/keyboard.jpg",
					specifications: "switch:blue;layout:US",
				},
			},
			expected: []items.Item{
				{
					ID:          "1",
					Name:        "Mouse",
					Description: "A mouse",
					Price:       29.99,
					Rating:      4.5,
					ImgURL:      "https://example.com/mouse.jpg",
					Specifications: map[string]string{
						"dpi": "1600",
					},
				},
				{
					ID:          "2",
					Name:        "Keyboard",
					Description: "A keyboard",
					Price:       89.99,
					Rating:      4.7,
					ImgURL:      "https://example.com/keyboard.jpg",
					Specifications: map[string]string{
						"switch": "blue",
						"layout": "US",
					},
				},
			},
			expectError: false,
		},
		{
			name: "item with empty specs",
			mockRows: []struct {
				id             string
				name           string
				description    string
				price          float32
				rating         float32
				imgURL         string
				specifications string
			}{
				{
					id:             "1",
					name:           "Mouse",
					description:    "A mouse",
					price:          29.99,
					rating:         4.5,
					imgURL:         "https://example.com/mouse.jpg",
					specifications: "",
				},
			},
			expected: []items.Item{
				{
					ID:             "1",
					Name:           "Mouse",
					Description:    "A mouse",
					Price:          29.99,
					Rating:         4.5,
					ImgURL:         "https://example.com/mouse.jpg",
					Specifications: map[string]string{},
				},
			},
			expectError: false,
		},
		{
			name: "empty result set",
			mockRows: []struct {
				id             string
				name           string
				description    string
				price          float32
				rating         float32
				imgURL         string
				specifications string
			}{},
			expected:    []items.Item{},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("failed to create mock: %v", err)
			}
			defer db.Close()

			// Setup mock rows
			rows := sqlmock.NewRows([]string{"id", "name", "description", "price", "rating", "image_url", "specifications"})
			for _, row := range tt.mockRows {
				rows.AddRow(row.id, row.name, row.description, row.price, row.rating, row.imgURL, row.specifications)
			}

			mock.ExpectQuery("SELECT").WillReturnRows(rows)

			// Execute query to get rows
			queryRows, err := db.Query("SELECT id, name, description, price, rating, image_url, specifications FROM items")
			if err != nil {
				t.Fatalf("failed to execute query: %v", err)
			}
			defer queryRows.Close()

			// Create repository and test mapResults
			logger := pkg.NewLogger()
			repo := &ItemRepository{log: logger}

			got, err := repo.mapResults(queryRows)

			if tt.expectError && err == nil {
				t.Error("expected error but got none")
				return
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(got) != len(tt.expected) {
				t.Errorf("got %d items, expected %d", len(got), len(tt.expected))
				return
			}

			for i, item := range got {
				exp := tt.expected[i]
				if item.ID != exp.ID {
					t.Errorf("item[%d].ID: got=%s, expected=%s", i, item.ID, exp.ID)
				}
				if item.Name != exp.Name {
					t.Errorf("item[%d].Name: got=%q, expected=%q", i, item.Name, exp.Name)
				}
				if item.Description != exp.Description {
					t.Errorf("item[%d].Description: got=%q, expected=%q", i, item.Description, exp.Description)
				}
				if item.Price != exp.Price {
					t.Errorf("item[%d].Price: got=%f, expected=%f", i, item.Price, exp.Price)
				}
				if item.Rating != exp.Rating {
					t.Errorf("item[%d].Rating: got=%f, expected=%f", i, item.Rating, exp.Rating)
				}
				if item.ImgURL != exp.ImgURL {
					t.Errorf("item[%d].ImgURL: got=%q, expected=%q", i, item.ImgURL, exp.ImgURL)
				}

				// Check specifications map
				if len(item.Specifications) != len(exp.Specifications) {
					t.Errorf("item[%d].Specifications: got %d specs, expected %d",
						i, len(item.Specifications), len(exp.Specifications))
				}
				for key, expectedVal := range exp.Specifications {
					gotVal, exists := item.Specifications[key]
					if !exists {
						t.Errorf("item[%d].Specifications: missing key %q", i, key)
						continue
					}
					if gotVal != expectedVal {
						t.Errorf("item[%d].Specifications[%q]: got=%q, expected=%q",
							i, key, gotVal, expectedVal)
					}
				}
			}
		})
	}
}
