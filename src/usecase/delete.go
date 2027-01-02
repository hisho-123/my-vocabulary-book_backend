package usecase

import (
	"backend/src/domain"
	"backend/src/interface/gateway"
	"fmt"
	"log"
)

func DeleteBook(requestHeader string, input domain.BookInput) error {
	claims, err := domain.ValidateToken(requestHeader)
	if err != nil {
		return err
	}

	book, err := gateway.GetBookByBookId(input.BookId)
	if err != nil {
		return err
	}
	// 共通教材は所有者が存在せず、すべての利用者からの削除を拒否する。
	if book.IsShared || book.UserId == nil || *book.UserId != claims.UserId {
		log.Printf("error: UserId in token did not match the one in the bookId: %v.", input.BookId)
		return fmt.Errorf(domain.Forbidden)
	}

	err = gateway.DeleteBookByBookId(input.BookId)
	if err != nil {
		return err
	}

	return nil
}
