package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"api/pkg/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("failed to connect to test database")
	}
	db.AutoMigrate(&models.User{})
	return db
}

func TestCreateUser_TableDriven(t *testing.T) {
	tests := []struct {
		name         string
		inputBody    models.User
		expectedCode int
		expectedInDB bool
	}{
		{
			name:         "Success - Valid User",
			inputBody:    models.User{Name: "Table User", Email: "table@test.com"},
			expectedCode: http.StatusCreated,
			expectedInDB: true,
		},
		{
			name:         "Fail - Empty Name",
			inputBody:    models.User{Name: "", Email: "no-name@test.com"},
			expectedCode: http.StatusBadRequest,
			expectedInDB: false,
		},
		{
			name:         "Fail - Invalid Email",
			inputBody:    models.User{Name: "Bad Email", Email: "not-an-email"},
			expectedCode: http.StatusBadRequest,
			expectedInDB: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupTestDB()
			h := NewUserHandler(db)

			jsonValue, _ := json.Marshal(tt.inputBody)
			req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonValue))
			w := httptest.NewRecorder()

			h.CreateUser(w, req)

			if w.Code != tt.expectedCode {
				t.Errorf("Expected status %d, got %d", tt.expectedCode, w.Code)
			}

			var count int64
			db.Model(&models.User{}).Where("email = ?", tt.inputBody.Email).Count(&count)

			if tt.expectedInDB && count == 0 {
				t.Error("Expected user to be in DB, but not found")
			}
			if !tt.expectedInDB && count > 0 {
				t.Error("Expected user NOT to be in DB, but found one")
			}
		})
	}
}
