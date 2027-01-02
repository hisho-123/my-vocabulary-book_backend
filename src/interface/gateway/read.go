package gateway

import (
	"backend/src/domain"
	"backend/src/infra/db"
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func GetBookListByUserId(userId int) (books []domain.Book, err error) {
	db := db.OpenDB()
	defer db.Close()

	// 所有者なし＋共有キーを持つ運営教材だけを一覧に加え、個人データを公開しない。
	queryGetBookList := "select book_id, book_name, first_review, (select count(*) from words where words.book_id = books.book_id), (user_id is null and shared_key is not null) from books where user_id = ? or (user_id is null and shared_key is not null) order by (user_id is null and shared_key is not null) desc, book_id asc"

	var bookId int
	var bookName string
	var firstReview sql.NullString
	var wordCount int
	var isShared bool

	rows, err := db.Query(queryGetBookList, userId)
	if err != nil {
		log.Println("error: ", err)
		return nil, fmt.Errorf(domain.InternalServerError)
	}

	defer rows.Close()
	for rows.Next() {
		if err := rows.Scan(&bookId, &bookName, &firstReview, &wordCount, &isShared); err != nil {
			log.Println("error: ", err)
			return nil, fmt.Errorf(domain.InternalServerError)
		}

		books = append(books, domain.Book{
			Id:          bookId,
			IsShared:    isShared,
			Name:        bookName,
			FirstReview: firstReview.String,
			WordCount:   wordCount,
		})
	}

	if err := rows.Err(); err != nil {
		log.Println("error: ", err)
		return nil, fmt.Errorf(domain.InternalServerError)
	}

	return books, nil
}

func GetBookByBookId(bookId int) (book *domain.GetBookOutput, err error) {
	db := db.OpenDB()
	defer db.Close()

	// 構造体の初期化
	book = &domain.GetBookOutput{}

	// 単語帳の名前を取得
	queryGetBook := "select user_id, book_name, (user_id is null and shared_key is not null) from books where book_id = ?"
	err = db.QueryRow(queryGetBook, bookId).Scan(&book.UserId, &book.BookName, &book.IsShared)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Println("error: book not found with book_id:", bookId)
			return nil, fmt.Errorf(domain.NotFound)
		}
		log.Println("error: ", err)
		return nil, fmt.Errorf(domain.InternalServerError)
	}

	// 単語取得
	queryRowWords := "select word_id, word, translated_word from words where book_id = ? order by word_id asc"
	wordsRows, err := db.Query(queryRowWords, bookId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Println("error: ", err)
			return nil, fmt.Errorf(domain.InternalServerError)
		}
		log.Println("error: ", err)
		return nil, fmt.Errorf(domain.InternalServerError)
	}

	defer wordsRows.Close()
	var wordId int
	var word string
	var translated string

	for wordsRows.Next() {
		if err := wordsRows.Scan(&wordId, &word, &translated); err != nil {
			log.Println("error: ", err)
			return nil, fmt.Errorf(domain.InternalServerError)
		}

		book.Words = append(book.Words, domain.Word{
			Id:         wordId,
			Word:       word,
			Translated: translated,
		})
	}

	if err := wordsRows.Err(); err != nil {
		log.Println("error: ", err)
		return nil, fmt.Errorf(domain.InternalServerError)
	}

	return book, nil
}
