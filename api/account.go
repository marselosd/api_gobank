package api

import (
	db "GoBank/db/sqlc"
	"database/sql"
	"github.com/gin-gonic/gin"
	"net/http"
)

type createAccountRequest struct {
	Owner    string `json:"owner" binding:"required"`
	Currency string `json:"currency" binding:"required,oneof=BRL EUR USD JPY"`
}

type getAccountRequest struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}

type listAccountRequest struct {
	PageID int32 `form:"page_id" binding:"required,min=1"`
	PageSize int32 `form:"page_size" binding:"required,min=5,max=10"`
}

type updateAccountRequest struct {
	ID int64 `json:"id" binding:"required,min=1"`
	Balance int64 `json:"balance" binding:"required,min=0"`
}

type deleteAccountRequest struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}

func (server *Server) getAccount(ctx *gin.Context) {
	var request getAccountRequest

	err := ctx.ShouldBindUri(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, jsonErrorResponse(err))
		return
	}

	account, err := server.store.GetAccount(ctx, request.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			ctx.JSON(http.StatusNotFound, jsonErrorResponse(err))
			return
		}

		ctx.JSON(http.StatusInternalServerError, jsonErrorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, account)
}

func (server *Server) listAccount(ctx *gin.Context) {
	var request listAccountRequest
	err := ctx.ShouldBindQuery(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, jsonErrorResponse(err))
		return
	}

	arg := db.ListAccountsParams {
		Limit: request.PageSize,
		Offset: (request.PageID - 1) * request.PageSize,
	}
	accounts, err := server.store.ListAccounts(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, jsonErrorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, accounts)
}

func (server *Server) createAccount(ctx *gin.Context) {
	var request createAccountRequest

	err := ctx.ShouldBindJSON(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, jsonErrorResponse(err))
		return
	}

	create := db.CreateAccountParams{
		Owner:    request.Owner,
		Currency: request.Currency,
		Balance:  0,
	}

	account, err := server.store.CreateAccount(ctx, create)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, jsonErrorResponse(err))
		return
	}

	ctx.JSON(http.StatusCreated, account)
}


func (server *Server) updateAccount(ctx *gin.Context) {
	var request updateAccountRequest
	err := ctx.ShouldBindJSON(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, jsonErrorResponse(err))
		return
	}

	update := db.UpdateAccountParams {
		ID: request.ID,
		Balance: request.Balance,
	}

	account, err := server.store.UpdateAccount(ctx, update)
	if err != nil {
		if err == sql.ErrNoRows {
			ctx.JSON(http.StatusNotFound, jsonErrorResponse(err))
			return
		}

		ctx.JSON(http.StatusInternalServerError, jsonErrorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, account)
}


func (server *Server) deleteAccount(ctx *gin.Context) {
	var request deleteAccountRequest
	err := ctx.ShouldBindUri(&request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, jsonErrorResponse(err))
		return
	}

	err = server.store.DeleteAccount(ctx, request.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			ctx.JSON(http.StatusNotFound, jsonErrorResponse(err))
			return
		}

		ctx.JSON(http.StatusInternalServerError, jsonErrorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, "Ok")
}