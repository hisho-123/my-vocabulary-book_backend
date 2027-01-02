//go:build integration

package controller_test

import (
	"backend/src/domain"
	approuter "backend/src/infra"
	"backend/src/infra/db"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestBIAdditional01BookListWordCount(t *testing.T) {
	if os.Getenv("DB_NAME") == "" || os.Getenv("JWT_KEY") == "" {
		t.Fatal("BI-追加-01 requires isolated DB_* configuration and JWT_KEY")
	}
	connection := db.OpenDB()
	t.Cleanup(func() { connection.Close() })
	insert := func(query string, values ...any) int64 {
		t.Helper()
		result, err := connection.Exec(query, values...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	seed := time.Now().UnixNano()
	userA := insert("insert into users (user_name, password) values (?, ?)", fmt.Sprintf("bi_count_a_%d", seed), "test")
	t.Cleanup(func() {
		if _, err := connection.Exec("delete from users where user_id = ?", userA); err != nil {
			t.Error(err)
		}
	})
	userB := insert("insert into users (user_name, password) values (?, ?)", fmt.Sprintf("bi_count_b_%d", seed), "test")
	t.Cleanup(func() {
		if _, err := connection.Exec("delete from users where user_id = ?", userB); err != nil {
			t.Error(err)
		}
	})
	populated := insert("insert into books (user_id, book_name) values (?, ?)", userA, "two words")
	insert("insert into books (user_id, book_name) values (?, ?)", userA, "empty")
	other := insert("insert into books (user_id, book_name) values (?, ?)", userB, "other owner")
	insert("insert into words (book_id, word, translated_word) values (?, ?, ?)", populated, "apple", "りんご")
	insert("insert into words (book_id, word, translated_word) values (?, ?, ?)", populated, "orange", "みかん")
	insert("insert into words (book_id, word, translated_word) values (?, ?, ?)", other, "other", "他")
	token, err := domain.CreateToken(int(userA))
	if err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	router := approuter.NewRouter()
	for attempt := 0; attempt < 2; attempt++ {
		request := httptest.NewRequest(http.MethodGet, "/api/book-list", nil)
		request.Header.Set("Token", token)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("attempt %d: status %d, body %s", attempt, response.Code, response.Body)
		}
		var actual []struct {
			Name  string `json:"bookName"`
			Count *int   `json:"wordCount"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &actual); err != nil {
			t.Fatal(err)
		}
		if len(actual) != 3 || actual[0].Name != "基本英単語" {
			t.Fatalf("expected shared book then A's 2 books, got %s", response.Body)
		}
		wanted := map[string]int{"two words": 2, "empty": 0}
		for _, book := range actual[1:] {
			count, exists := wanted[book.Name]
			if !exists || book.Count == nil || *book.Count != count {
				t.Fatalf("unexpected book/count: %s", response.Body)
			}
			delete(wanted, book.Name)
		}
		if len(wanted) != 0 {
			t.Fatalf("missing books: %v", wanted)
		}
	}
}
