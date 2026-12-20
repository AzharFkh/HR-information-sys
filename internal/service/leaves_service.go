package service

import (
	"context"
	"errors"
	"fmt"
	"hris-tools/internal/dto"
	"hris-tools/internal/models"
	"hris-tools/internal/repository"
	"hris-tools/internal/utils"
	"time"
)

type LeaveService interface {
	Create(leave dto.CreateLeaveRequestReq) (*models.LeaveRequest, error)
	GetLeavesByPending(ctx context.Context) ([]models.LeaveRequest, error)
	GetLeavesByUser(ctx context.Context, userID uint) ([]models.LeaveRequest, error)
	GetLeaveTypes(ctx context.Context) ([]models.LeaveType, error)
	GetLeaveBalance(ctx context.Context, userID uint) (*models.LeaveBalance, error)
	UpdateStatus(ctx context.Context, req *dto.UpdateLeaveStatusReq) error
}

type leaveService struct {
	repo repository.LeavesRepository
}

func NewLeaveService(repo repository.LeavesRepository) LeaveService {
	return &leaveService{repo}
}

func (s *leaveService) Create(req dto.CreateLeaveRequestReq) (*models.LeaveRequest, error) {

	dateLayout := "2006-01-02"

	startDate, err := time.Parse(dateLayout, req.StartDate)
	if err != nil {
		return nil, utils.BadRequest("format tanggal mulai salah, gunakan YYYY-MM-DD", err)
	}

	endDate, err := time.Parse(dateLayout, req.EndDate)
	if err != nil {
		return nil, utils.BadRequest("format tanggal selesai salah, gunakan YYYY-MM-DD", err)
	}

	if startDate.After(endDate) {
		return nil, utils.BadRequest("Tanggal mulai tidak boleh lebih dari tanggal selesai")
	}

	durationInHours := endDate.Sub(startDate).Hours()
	requestedDays := int(durationInHours/24) + 1

	leaveType, err := s.repo.LeaveTypeByID(req.LeaveTypeID)
	if err != nil {
		return nil, utils.NotFound("jenis cuti tidak ditemukan", err)
	}

	if leaveType.IsDeductQuota {
		leaveBalance, err := s.repo.LeaveBalanceByID(req.UserID)
		if err != nil {
			return nil, utils.BadRequest("jatah cuti user tidak dapat ditemukan", err)
		}

		if leaveBalance.Quota-leaveBalance.Used < requestedDays {
			return nil, utils.BadRequest("jatah cuti tidak mencukupi", utils.ErrInsufficientQuota)
		}
	}

	newLeave := models.LeaveRequest{
		UserID:      req.UserID,
		LeaveTypeID: req.LeaveTypeID,
		StartDate:   startDate,
		EndDate:     endDate,
		Reason:      req.Reason,
		Status:      models.StatusPending,
		LeaveType:   *leaveType,
	}

	err = s.repo.Create(&newLeave)
	if err != nil {
		return nil, utils.Internal("terjadi kesalahan saat membuat pengajuan cuti", fmt.Errorf("gagal menyimpan pengajuan ke database: %w", err))
	}

	return &newLeave, nil
}

func (s *leaveService) GetLeavesByPending(ctx context.Context) ([]models.LeaveRequest, error) {
	leaves, err := s.repo.GetAllPending(ctx)

	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data pending: %w", err) //gunakan %w
	}

	return leaves, nil // slice models
}

func (s *leaveService) GetLeavesByUser(ctx context.Context, userID uint) ([]models.LeaveRequest, error) {
	leaves, err := s.repo.LeaveByUserID(ctx, userID)

	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data cuti: %w", err)
	}
	return leaves, nil
}

func (s *leaveService) GetLeaveTypes(ctx context.Context) ([]models.LeaveType, error) {
	types, err := s.repo.GetAllLeaveTypes(ctx)
	if err != nil {
		return nil, utils.Internal("gagal mengambil jenis cuti", fmt.Errorf("get all leave types: %w", err))
	}
	return types, nil
}

func (s *leaveService) GetLeaveBalance(ctx context.Context, userID uint) (*models.LeaveBalance, error) {
	balance, err := s.repo.LeaveBalanceByID(userID)
	if err != nil {
		return nil, utils.NotFound("jatah cuti user tidak ditemukan", err)
	}
	return balance, nil
}

func (s *leaveService) UpdateStatus(ctx context.Context, req *dto.UpdateLeaveStatusReq) error {

	leave, err := s.repo.LeaveByID(req.LeaveID)

	if err != nil {
		return utils.NotFound("pengajuan cuti tidak ditemukan", err)
	}
	if leave.Status != models.StatusPending {
		return utils.BadRequest("hanya pengajuan berstatus PENDING yang dapat diproses", utils.ErrLeaveNotPending)
	}

	switch req.Status {
	case models.StatusApproved:
		durationInHours := leave.EndDate.Sub(leave.StartDate).Hours()
		requestedDays := uint(durationInHours/24) + 1 // +1 karena hari dimulai

		if leave.LeaveType.IsDeductQuota {
			leaveBalance, err := s.repo.LeaveBalanceByID(leave.UserID)
			if err != nil {
				return utils.BadRequest("kuota cuti tidak dapat ditemukan", err)
			}

			if leaveBalance.Used+int(requestedDays) > leaveBalance.Quota {
				if err := s.repo.RejectedLeave(ctx, req.LeaveID, req.HRID); err != nil {
					return utils.Internal("gagal memproses pengajuan cuti", fmt.Errorf("gagal menolak otomatis pengajuan cuti: %w", err))
				}
				return utils.BadRequest("gagal disetujui: kuota cuti karyawan tidak mencukupi", utils.ErrInsufficientQuota)
			}
		}

		params := repository.ApproveLeaveParams{
			LeaveID:     req.LeaveID,
			HRID:        req.HRID,
			EmployeeID:  leave.UserID,
			ReqDays:     requestedDays,
			DeductQuota: leave.LeaveType.IsDeductQuota,
		}

		if err := s.repo.ApprovedLeave(ctx, &params); err != nil {
			if errors.Is(err, utils.ErrLeaveNotPending) {
				return utils.BadRequest("hanya pengajuan berstatus PENDING yang dapat diproses", err)
			}
			if errors.Is(err, utils.ErrInsufficientQuota) {
				return utils.BadRequest("gagal disetujui: kuota cuti karyawan tidak mencukupi", err)
			}
			return utils.Internal("gagal menyetujui pengajuan cuti", fmt.Errorf("gagal menyetujui pengajuan cuti: %w", err))
		}
		return nil
	case models.StatusRejected:
		if err := s.repo.RejectedLeave(ctx, req.LeaveID, req.HRID); err != nil {
			if errors.Is(err, utils.ErrLeaveNotPending) {
				return utils.BadRequest("hanya pengajuan berstatus PENDING yang dapat diproses", err)
			}
			return utils.Internal("gagal menolak pengajuan cuti", fmt.Errorf("gagal menolak pengajuan cuti: %w", err))
		}
		return nil
	default:
		return utils.BadRequest("status tidak valid")
	}
}
