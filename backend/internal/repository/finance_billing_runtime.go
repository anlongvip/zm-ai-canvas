package repository

import (
	"errors"
	"strings"
	"time"

	"yingce/backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// guardRefundableBillingOrder enforces the fork invariant that an uncertain
// runtime-recovery order whose reservation was already refunded cannot be
// refunded a second time (which would consume another order's reserved credits).
func guardRefundableBillingOrder(order model.BillingOrder) error {
	if order.IsRefundedRuntimeReview() {
		return ErrBillingStateConflict
	}
	return nil
}

// SettleBillingOrderWithRunningHubRuntime settles a RunningHub video order
// using actual upstream execution duration (ms) for cost accounting while
// permitting fixed-request sale orders.
func (r *Repository) SettleBillingOrderWithRunningHubRuntime(id string, providerRequestID string, durationMs int64) error {
	return r.settleBillingOrder(id, providerRequestID, &durationMs, true)
}

// CloseRefundedRuntimeBillingReview records an operator's decision to keep the
// original refund. Its reservation was already released; no money moves here.
func (r *Repository) CloseRefundedRuntimeBillingReview(id, actorUserID, note string) error {
	if strings.TrimSpace(actorUserID) == "" || strings.TrimSpace(note) == "" {
		return errors.New("runtime billing review requires an operator and a note")
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		var order model.BillingOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, "id = ?", id).Error; err != nil {
			return err
		}
		if !order.SupportsVideoRuntimeSettlement() ||
			order.RefundedAt == nil || order.ActualAmountMicrocredits != 0 || order.SettledAt != nil || order.RefundedAmountMicrocredits != order.AmountMicrocredits {
			return ErrBillingStateConflict
		}
		if order.Status == model.BillingStatusRefunded && order.ResolvedBy != "" {
			return nil
		}
		if order.Status != model.BillingStatusUncertain {
			return ErrBillingStateConflict
		}
		updated := tx.Model(&model.BillingOrder{}).Where("id = ? AND status = ?", id, order.Status).
			Updates(map[string]any{"status": model.BillingStatusRefunded, "error": "", "resolved_by": actorUserID, "resolution_note": note, "updated_at": time.Now()})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrBillingStateConflict
		}
		return nil
	})
}
