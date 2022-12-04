package usecase

import (
	"context"
	"ege_preparation_platform/pkg/repository"

	log "github.com/sirupsen/logrus"
)

type transactionUsecase struct {
	transactionMySQLRepo repository.TransactionMySQLRepository
	courseMySQLRepo      repository.CourseMySQLRepository
}

func NewTransactionUsecase(transactionMySQLRepo repository.TransactionMySQLRepository, courseMySQLRepo repository.CourseMySQLRepository) repository.TransactionUsecase {
	return &transactionUsecase{
		transactionMySQLRepo: transactionMySQLRepo,
		courseMySQLRepo:      courseMySQLRepo,
	}
}

func (tu *transactionUsecase) CreateTransaction(ctx context.Context, req repository.TransactionRequest) (transaction repository.Transaction, err error) {
	course, err := tu.courseMySQLRepo.SelectCourseByID(ctx, req.CourseID)
	if err != nil {
		log.Error(err)
		return
	}
	req.Price = course.Price

	id, err := tu.transactionMySQLRepo.InsertTransaction(ctx, req)
	if err != nil {
		log.Error(err)
		return
	}

	transaction, err = tu.transactionMySQLRepo.SelectTransactionByID(ctx, id)
	if err != nil {
		log.Error(err)
		return
	}

	return
}

func (tu *transactionUsecase) GetTransactionByID(ctx context.Context, id int64) (transaction repository.Transaction, err error) {
	transaction, err = tu.transactionMySQLRepo.SelectTransactionByID(ctx, id)
	if err != nil {
		log.Error(err)
		return
	}

	return
}
