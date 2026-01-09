package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"api/pkg/models"

	"golang.org/x/crypto/bcrypt"
)

func TestRegister(t *testing.T) {
	tests := []struct {
		name         string
		inputBody    map[string]string
		expectedCode int
		shouldExist  bool
	}{
		{
			name:         "Success - New User",
			inputBody:    map[string]string{"name": "New User", "email": "new@test.com", "password": "password123"},
			expectedCode: http.StatusCreated,
			shouldExist:  true,
		},
		{
			name:         "Fail - Missing Name",
			inputBody:    map[string]string{"name": "", "email": "noname@test.com", "password": "password123"},
			expectedCode: http.StatusBadRequest,
			shouldExist:  false,
		},
		{
			name:         "Fail - Missing Password",
			inputBody:    map[string]string{"name": "User", "email": "nopass@test.com", "password": ""},
			expectedCode: http.StatusBadRequest, // Validation error = 400
			shouldExist:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupTestDB()
			h := NewUserHandler(db)

			jsonValue, _ := json.Marshal(tt.inputBody)
			req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonValue))
			w := httptest.NewRecorder()

			h.Register(w, req)

			if w.Code != tt.expectedCode {
				t.Errorf("Expected status %d, got %d", tt.expectedCode, w.Code)
			}

			if tt.shouldExist {
				var user models.User
				db.First(&user, "email = ?", tt.inputBody["email"])

				if user.Password == tt.inputBody["password"] {
					t.Fatal("SECURITY FAIL: Password was stored in plain text!")
				}

				// Verify the hash is actually valid for that password
				err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(tt.inputBody["password"]))
				if err != nil {
					t.Errorf("Password hash does not match input password")
				}
			}
		})
	}
}
func TestLogin(t *testing.T) {
	db := setupTestDB()
	h := NewUserHandler(db)

	password := "secret123"
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), 14)

	existingUser := models.User{
		Email:    "existing@test.com",
		Password: string(hashed),
		Name:     "Existing User",
	}
	db.Create(&existingUser)

	tests := []struct {
		name         string
		inputBody    map[string]string
		expectedCode int
		expectToken  bool
	}{
		{
			name:         "Success - Correct Password",
			inputBody:    map[string]string{"email": "existing@test.com", "password": "secret123"},
			expectedCode: http.StatusOK,
			expectToken:  true,
		},
		{
			name:         "Fail - Wrong Password",
			inputBody:    map[string]string{"email": "existing@test.com", "password": "wrongpassword"},
			expectedCode: http.StatusUnauthorized,
			expectToken:  false,
		},
		{
			name:         "Fail - User Not Found",
			inputBody:    map[string]string{"email": "ghost@test.com", "password": "secret123"},
			expectedCode: http.StatusUnauthorized,
			expectToken:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonValue, _ := json.Marshal(tt.inputBody)
			req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(jsonValue))
			w := httptest.NewRecorder()

			h.Login(w, req)

			if w.Code != tt.expectedCode {
				t.Errorf("Expected status %d, got %d", tt.expectedCode, w.Code)
			}

			// Check if we got a token back
			if tt.expectToken {
				var response map[string]string
				json.Unmarshal(w.Body.Bytes(), &response)

				if _, ok := response["token"]; !ok {
					t.Error("Expected token in response, got none")
				}
			}
		})
	}
}
