//go:build integration

package controller_test

import (
	"backend/src/domain"
	approuter "backend/src/infra"
	"backend/src/infra/db"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestBISharedBooks(t *testing.T) {
	if os.Getenv("DB_NAME") == "" || os.Getenv("JWT_KEY") == "" {
		t.Fatal("isolated DB_* and JWT_KEY required")
	}
	conn := db.OpenDB()
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	insert := func(q string, args ...any) int {
		t.Helper()
		r, e := conn.Exec(q, args...)
		if e != nil {
			t.Fatal(e)
		}
		id, e := r.LastInsertId()
		if e != nil {
			t.Fatal(e)
		}
		return int(id)
	}
	router := approuter.NewRouter()
	call := func(method, path, token, body string, want int) []byte {
		t.Helper()
		r := httptest.NewRequest(method, "/api"+path, bytes.NewBufferString(body))
		if token != "" {
			r.Header.Set("Token", token)
		}
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, want, w.Body)
		}
		return w.Body.Bytes()
	}
	var shared int
	if e := conn.QueryRow("select book_id from books where user_id is null and shared_key='starter-en-ja'").Scan(&shared); e != nil {
		t.Fatal(e)
	}
	users := []int{}
	books := []int{}
	tokens := []string{}
	for i := 0; i < 2; i++ {
		u := insert("insert into users(user_name,password) values(?,?)", fmt.Sprintf("shared_%d_%d", i, time.Now().UnixNano()), "test")
		users = append(users, u)
		t.Cleanup(func() {
			if _, err := conn.Exec("delete from users where user_id=?", u); err != nil {
				t.Errorf("cleanup user %d: %v", u, err)
			}
		})
		b := insert("insert into books(user_id,book_name) values(?,?)", u, "private")
		books = append(books, b)
		insert("insert into words(book_id,word,translated_word) values(?,?,?)", b, "private", "個人")
		token, e := domain.CreateToken(u)
		if e != nil {
			t.Fatal(e)
		}
		tokens = append(tokens, token)
	}
	path := fmt.Sprintf("/book?bookId=%d", shared)
	del := fmt.Sprintf(`{"bookId":%d}`, shared)
	var original []byte
	t.Run("BI-共通-01", func(t *testing.T) {
		expected := [][2]string{{"apple", "りんご"}, {"water", "水"}, {"bread", "パン"}, {"milk", "牛乳"}, {"book", "本"}, {"chair", "いす"}, {"window", "窓"}, {"morning", "朝"}, {"school", "学校"}, {"friend", "友だち"}, {"walk", "歩く"}, {"listen", "聞く"}}
		for i, token := range tokens {
			raw := call("GET", "/book-list", token, "", 200)
			var list []domain.GetBookListOutput
			if e := json.Unmarshal(raw, &list); e != nil {
				t.Fatal(e)
			}
			if len(list) != 2 || list[0].BookId != shared || !list[0].IsShared || list[0].WordCount != 12 || list[1].BookId != books[i] || list[1].IsShared {
				t.Fatalf("bad list: %s", raw)
			}
			raw = call("GET", path, token, "", 200)
			var book domain.GetBookOutput
			if e := json.Unmarshal(raw, &book); e != nil {
				t.Fatal(e)
			}
			if book.UserId != nil || !book.IsShared || book.BookName != "基本英単語" || len(book.Words) != 12 {
				t.Fatalf("bad shared: %s", raw)
			}
			for j, w := range book.Words {
				if w.Word != expected[j][0] || w.Translated != expected[j][1] || (j > 0 && w.Id <= book.Words[j-1].Id) {
					t.Fatalf("bad cards: %s", raw)
				}
			}
			if i == 0 {
				original = raw
			} else if !bytes.Equal(original, raw) {
				t.Fatal("shared differs by user")
			}
			raw = call("GET", fmt.Sprintf("/book?bookId=%d", books[i]), token, "", 200)
			if e := json.Unmarshal(raw, &book); e != nil {
				t.Fatal(e)
			}
			if book.UserId == nil || *book.UserId != users[i] || book.IsShared {
				t.Fatalf("bad owner: %s", raw)
			}
			call("GET", fmt.Sprintf("/book?bookId=%d", books[1-i]), token, "", 403)
			call("DELETE", "/book-delete", token, fmt.Sprintf(`{"bookId":%d}`, books[1-i]), 403)
			call("GET", "/book?bookId=2147483647", token, "", 404)
			call("DELETE", "/book-delete", token, `{"bookId":2147483647}`, 404)
		}
		// 作成JSONの所有者や共有フラグに権限を与えず、認証本人の個人単語帳に固定する。
		call("POST", "/book", tokens[0], fmt.Sprintf(`{"userId":%d,"isShared":true,"shared_key":"evil","bookName":"created","words":[{"word":"safe","translated":"安全"}]}`, users[1]), 200)
		var owner int
		var key *string
		e := conn.QueryRow("select user_id,shared_key from books where user_id=? and book_name='created'", users[0]).Scan(&owner, &key)
		if e != nil || owner != users[0] || key != nil {
			t.Fatalf("create owner/key: %d %v %v", owner, key, e)
		}
	})
	t.Run("BI-共通-02", func(t *testing.T) {
		for _, token := range []string{"", "invalid"} {
			call("GET", "/book-list", token, "", 401)
			call("GET", path, token, "", 401)
			call("DELETE", "/book-delete", token, del, 401)
		}
		call("DELETE", "/book-delete", tokens[0], del, 403)
		if !bytes.Equal(original, call("GET", path, tokens[1], "", 200)) {
			t.Fatal("changed after rejected delete")
		}
	})
	t.Run("BI-共通-03", func(t *testing.T) {
		call("DELETE", "/user-delete", tokens[0], "", 200)
		for _, q := range []struct {
			sql string
			id  int
		}{{"select count(*) from users where user_id=?", users[0]}, {"select count(*) from books where user_id=?", users[0]}, {"select count(*) from words where book_id=?", books[0]}} {
			var n int
			if e := conn.QueryRow(q.sql, q.id).Scan(&n); e != nil || n != 0 {
				t.Fatalf("cascade: %s %d %v", q.sql, n, e)
			}
		}
		call("GET", fmt.Sprintf("/book?bookId=%d", books[1]), tokens[1], "", 200)
		if !bytes.Equal(original, call("GET", path, tokens[1], "", 200)) {
			t.Fatal("shared lost after account deletion")
		}
	})
}
