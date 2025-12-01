package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/kianiomid/mamak/src/domain/ports"
	"github.com/kianiomid/mamak/src/presentation/http/requests"
	"github.com/kianiomid/mamak/src/presentation/http/response"
)

type SessionHandler struct {
	sessionService ports.ISessionService
}

func NewSessionHandler(sessionSrv ports.ISessionService) *SessionHandler {
	return &SessionHandler{
		sessionService: sessionSrv,
	}
}

func (h *SessionHandler) RecordSession(ctx *gin.Context) {
	var childIdRequest requests.GetChildIdRequest
	if err := ctx.ShouldBindUri(&childIdRequest); err != nil {
		response.RespUnprocessableEntity(ctx, response.ErrUnprocessableEntity)
		return
	}

	var request requests.RecordSession
	if err := ctx.ShouldBindJSON(&request); err != nil {
		response.RespUnprocessableEntity(ctx, response.ErrUnprocessableEntity)
		return
	}

	r, err := request.RequestToEntity()
	if err != nil {
		response.RespUnprocessableEntity(ctx, err)
		return
	}
	r.ChildID = childIdRequest.RequestToEntity().ChildID

	ps, err := h.sessionService.RecordSession(ctx, r)
	if err != nil {
		response.RespInternalError(ctx, response.ErrInternalError)
		return
	}

	if ps != nil {
		response.RespOKCreated(ctx, response.ToSessionRecordResponse(ps))
		return
	}

	response.RespNotFound(ctx, nil)
}

func (h *SessionHandler) GetSummary(ctx *gin.Context) {
	var request requests.GetChildIdRequest
	if err := ctx.ShouldBindUri(&request); err != nil {
		response.RespUnprocessableEntity(ctx, response.ErrUnprocessableEntity)
		return
	}

	var queryRequest requests.GetSummaryRequest
	if err := ctx.ShouldBindQuery(&queryRequest); err != nil {
		response.RespUnprocessableEntity(ctx, response.ErrUnprocessableEntity)
		return
	}

	r := request.RequestToEntity()
	subjectFilter := queryRequest.RequestToEntity()
	//subjectFilter := ctx.Query("subject")

	summary, err := h.sessionService.GetSummary(ctx, r.ChildID, subjectFilter)
	if err != nil {
		response.RespInternalError(ctx, response.ErrInternalError)
		return
	}

	if summary != nil {
		response.RespOK(ctx, summary)
		return
	}

	response.RespNotFound(ctx, nil)
}
