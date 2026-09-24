package echotest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func GenerateTestToken(t *testing.T, userID uint, secretKey string) string {
	claims := jwt.MapClaims{
		"ID":  float64(userID),
		"exp": time.Now().Add(time.Hour * 2).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		t.Fatalf("No se pudo generar el token de test: %v", err)
	}
	return tokenString
}

func CreateEchoContext(method, target string, body interface{}, params map[string]string, authToken string) (echo.Context, *httptest.ResponseRecorder) {
	var req *http.Request

	if body != nil {
		if str, ok := body.(string); ok {
			req = httptest.NewRequest(method, target, strings.NewReader(str))
		} else {
			jsonBytes, _ := json.Marshal(body)
			req = httptest.NewRequest(method, target, bytes.NewBuffer(jsonBytes))
		}
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	} else {
		req = httptest.NewRequest(method, target, nil)
	}

	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	rec := httptest.NewRecorder()
	e := echo.New()
	c := e.NewContext(req, rec)

	if params != nil {
		paramNames := make([]string, 0, len(params))
		paramValues := make([]string, 0, len(params))
		for k, v := range params {
			paramNames = append(paramNames, k)
			paramValues = append(paramValues, v)
		}
		c.SetParamNames(paramNames...)
		c.SetParamValues(paramValues...)
	}

	return c, rec
}

func AssertResponse(t *testing.T, rec *httptest.ResponseRecorder, expectedStatus int, expectedBodySubstring string) {
	t.Helper()
	if rec.Code != expectedStatus {
		t.Errorf("Expected status %d, got %d. Body: %s", expectedStatus, rec.Code, rec.Body.String())
	}
	if expectedBodySubstring != "" && !strings.Contains(rec.Body.String(), expectedBodySubstring) {
		t.Errorf("Expected body to contain '%s', got: %s", expectedBodySubstring, rec.Body.String())
	}
}
