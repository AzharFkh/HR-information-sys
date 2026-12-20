package handler

import (
	"context"
	"fmt"
	"hris-tools/internal/dto"
	"hris-tools/internal/service"
	"hris-tools/internal/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type LeaveHandler struct {
	leaveService service.LeaveService
}

func NewLeaveHandler(leaveService service.LeaveService) *LeaveHandler {
	return &LeaveHandler{leaveService}
}

func (h *LeaveHandler) CreateRequest(c *gin.Context) {
	var req dto.CreateLeaveRequestReq

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, utils.BadRequest(err.Error(), err))
		return
	}

	userID, err := utils.GetUserID(c)
	if err != nil {
		respondError(c, utils.Unauthorized(err.Error(), err))
		return
	}

	req.UserID = userID

	leave, err := h.leaveService.Create(req)
	if err != nil {
		respondError(c, err)
		return
	}

	responseDTO := dto.ToCreateLeaveResponse(leave)

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "leave request created",
		"data":    responseDTO,
	})
}

func (h *LeaveHandler) GetPendingRequest(c *gin.Context) {
	parentCtx := c.Request.Context()
	ctx, cancel := context.WithTimeout(parentCtx, 2*time.Second)
	defer cancel()

	leaves, err := h.leaveService.GetLeavesByPending(ctx)
	if err != nil {
		respondError(c, err)
		return
	}

	leaveResponses := dto.ToLeaveResponseList(leaves)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "berhasil mengambil daftar antrean cuti",
		"data":    leaveResponses,
	})
}

func (h *LeaveHandler) GetAllLeave(c *gin.Context) {
	parentCtx := c.Request.Context()
	ctx, cancel := context.WithTimeout(parentCtx, 2*time.Second)
	defer cancel()

	userID, err := utils.GetUserID(c)
	if err != nil {
		respondError(c, utils.Unauthorized(err.Error(), err))
		return
	}

	leaves, err := h.leaveService.GetLeavesByUser(ctx, userID)
	if err != nil {
		respondError(c, err)
		return
	}

	leaveResponses := dto.ToLeaveResponseList(leaves)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "berhasil mengambil daftar pengajuan cuti",
		"data":    leaveResponses,
	})
}

func (h *LeaveHandler) GetLeaveTypes(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	types, err := h.leaveService.GetLeaveTypes(ctx)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "berhasil mengambil daftar jenis cuti",
		"data":    dto.ToLeaveTypeResponseList(types),
	})
}

func (h *LeaveHandler) GetMyBalance(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	userID, err := utils.GetUserID(c)
	if err != nil {
		respondError(c, utils.Unauthorized(err.Error(), err))
		return
	}

	balance, err := h.leaveService.GetLeaveBalance(ctx, userID)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "berhasil mengambil sisa kuota cuti",
		"data":    dto.ToLeaveBalanceResponse(balance),
	})
}

func (h *LeaveHandler) UpdateStatus(c *gin.Context) {
	ctx := c.Request.Context()

	HRID, err := utils.GetUserID(c)
	if err != nil {
		respondError(c, utils.Unauthorized(err.Error(), err))
		return
	}

	idParam := c.Param("id")
	leaveID, err := strconv.Atoi(idParam)
	if err != nil || leaveID <= 0 {
		respondError(c, utils.BadRequest("ID pengajuan tidak valid", err))
		return
	}

	var req dto.UpdateLeaveStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, utils.BadRequest("jenis status salah", err))
		return
	}

	req.HRID = HRID
	req.LeaveID = uint(leaveID)

	if err := h.leaveService.UpdateStatus(ctx, &req); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("status pengajuan ID: %d berhasil diperbarui", req.LeaveID),
	})
}
