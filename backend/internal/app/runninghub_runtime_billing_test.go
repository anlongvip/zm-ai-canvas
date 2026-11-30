package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"gorm.io/gorm"
	"yingce/backend/internal/model"
	"yingce/backend/internal/provider/runninghub"
	"yingce/backend/internal/repository"
)

func newRunningHubBillingFixture(t *testing.T, sale, cost, available int64) (*Service, *gorm.DB, *model.Task) {
	t.Helper()
	db := newSQLiteTestDB(t)
	if err := db.AutoMigrate(&model.Task{}, &model.BillingOrder{}, &model.CreditAccount{}, &model.CreditLedgerEntry{}, &model.ApiCallLog{}, &model.SystemSetting{}); err != nil {
		t.Fatal(err)
	}
	ensureTestUsers(t, db, "runtime-user")
	svc := &Service{repo: repository.New(db)}
	task := &model.Task{
		ID: "runtime-task", UserID: "runtime-user", Type: "canvas_video", BillingOrderID: "runtime-order",
		ProviderRequestID: "rh-task", Status: model.TaskStatusRunning,
		InputJSON:  `{"mode":"video","config":{"channelId":"rh-channel","interfaceType":"runninghub-workflow-video","videoSeconds":"5"}}`,
		ResultJSON: `{"mode":"video","video":{"durationMs":5000},"usage":{"taskCostTime":120.1,"consumeCoins":15,"consumeMoney":"0.2"}}`,
	}
	if err := db.Create(task).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.CreditAccount{UserID: task.UserID, AvailableMicrocredits: available}).Error; err != nil {
		t.Fatal(err)
	}
	order := &model.BillingOrder{
		ID: task.BillingOrderID, UserID: task.UserID, TaskID: task.ID, IdempotencyKey: "task:runtime",
		ChannelID: "rh-channel", Capability: "video", BillingMode: "fixed_request", Status: model.BillingStatusRunning,
		UnitPriceMicrocredits: sale, Quantity: 1, MultiplierBasisPoints: 10000, AmountMicrocredits: sale,
		ReservedAmountMicrocredits: sale,
		BillingCostSnapshot: model.BillingCostSnapshot{CostBillingMode: "fixed_request", CostQuantity: 1,
			CostPricing: model.CreditCostPricing{Configured: true, UnitPriceMicrocredits: cost}},
	}
	if err := svc.repo.ReserveBillingOrder(order); err != nil {
		t.Fatal(err)
	}
	return svc, db, task
}

type runningHubTerminalOutput struct {
	*Service
}

func (*runningHubTerminalOutput) RegisterTaskOutputFromTask(model.Task) error { return nil }

func runningHubTerminalForTest(svc *Service, task *model.Task) *taskTerminalCoordinator {
	return &taskTerminalCoordinator{
		repo: &taskTerminalRepositoryStub{task: task}, billing: svc.taskBilling(),
		replay: &taskTerminalReplayStub{}, logger: &taskTerminalLoggerStub{}, outputs: &runningHubTerminalOutput{Service: svc},
		userFacingMessage: func(err error) string { return err.Error() },
	}
}

func TestRunningHubTerminalSettlesFixedRequestOnce(t *testing.T) {
	const (
		sale      = int64(3333)
		cost      = int64(2222)
		available = int64(10_000_000)
	)
	svc, db, task := newRunningHubBillingFixture(t, sale, cost, available)
	terminal := runningHubTerminalForTest(svc, task)
	for range 2 {
		if err := terminal.handleSuccess(task); err != nil {
			t.Fatal(err)
		}
	}
	order, err := svc.repo.BillingOrder(task.BillingOrderID)
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != model.BillingStatusSettled || order.BillingMode != "fixed_request" || order.Quantity != 1 || order.CostBillingMode != "fixed_request" || order.CostQuantity != 1 || order.ActualAmountMicrocredits != sale || order.ProviderRequestID != task.ProviderRequestID {
		t.Fatalf("incorrect fixed-price settlement: %#v", order)
	}
	actualCost, err := billingCreditCost(*order)
	if err != nil || actualCost == nil || *actualCost != cost {
		t.Fatalf("fixed-price cost = %v, %v", actualCost, err)
	}
	account, err := svc.repo.CreditAccount(task.UserID)
	if err != nil || account.AvailableMicrocredits != available-sale || account.ReservedMicrocredits != 0 {
		t.Fatalf("incorrect account: %#v, %v", account, err)
	}
	var consumes int64
	if err := db.Model(&model.CreditLedgerEntry{}).Where("billing_order_id = ? AND type = ?", order.ID, model.CreditLedgerConsume).Count(&consumes).Error; err != nil || consumes != 1 {
		t.Fatalf("consume ledger count = %d, %v", consumes, err)
	}
	var result struct {
		Usage map[string]any `json:"usage"`
	}
	if err := json.Unmarshal([]byte(task.ResultJSON), &result); err != nil || result.Usage["consumeMoney"] != "0.2" {
		t.Fatalf("provider usage audit changed: %#v, %v", result, err)
	}
}

func TestRunningHubFixedRequestSettlementDoesNotRequireRuntimeUsage(t *testing.T) {
	svc, _, task := newRunningHubBillingFixture(t, 3333, 2222, 10_000_000)
	task.ResultJSON = `{"mode":"video","video":{"durationMs":5000}}`
	if err := runningHubTerminalForTest(svc, task).handleSuccess(task); err != nil {
		t.Fatal(err)
	}
	order, err := svc.repo.BillingOrder(task.BillingOrderID)
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != model.BillingStatusSettled || order.ActualAmountMicrocredits != 3333 {
		t.Fatalf("settlement still depended on taskCostTime: %#v", order)
	}
}

func TestRunningHubSettlementFailureKeepsReservationForReview(t *testing.T) {
	for _, reason := range []string{"invalid mode", "zero price", "charge limit", "wrong owner", "invalid input"} {
		t.Run(reason, func(t *testing.T) {
			svc, db, task := newRunningHubBillingFixture(t, 3333, 2222, 100_000)
			switch reason {
			case "invalid mode":
				db.Model(&model.BillingOrder{}).Where("id = ?", task.BillingOrderID).Update("billing_mode", "token")
			case "zero price":
				db.Model(&model.BillingOrder{}).Where("id = ?", task.BillingOrderID).Updates(map[string]any{"amount_microcredits": 0, "reserved_amount_microcredits": 0})
			case "charge limit":
				db.Model(&model.BillingOrder{}).Where("id = ?", task.BillingOrderID).Updates(map[string]any{"charge_limit_set": true, "charge_limit_microcredits": 20_000})
			case "wrong owner":
				task.UserID = "someone-else"
			case "invalid input":
				task.InputJSON = "{"
			}
			if err := runningHubTerminalForTest(svc, task).handleSuccess(task); err == nil {
				t.Fatal("invalid settlement succeeded")
			}
			order, _ := svc.repo.BillingOrder(task.BillingOrderID)
			account, _ := svc.repo.CreditAccount("runtime-user")
			if order.Status != model.BillingStatusUncertain || account.ReservedMicrocredits != 3333 || order.ActualAmountMicrocredits != 0 {
				t.Fatalf("failed settlement changed funds: order=%#v account=%#v", order, account)
			}
		})
	}
}

func TestRunningHubBillingRefundedFixedRequestRecoveryChargesOnce(t *testing.T) {
	const available = int64(1_000_000)
	svc, _, task := newRunningHubBillingFixture(t, 3333, 2222, available)
	if err := svc.taskBilling().RefundBilling(task.BillingOrderID, "awaiting confirmation"); err != nil {
		t.Fatal(err)
	}
	task.ResultJSON = `{"mode":"video","video":{"durationMs":5000}}`
	for range 2 {
		if err := svc.settleRecoveredBilling(task, task.ProviderRequestID); err != nil {
			t.Fatal(err)
		}
	}
	order, err := svc.repo.BillingOrder(task.BillingOrderID)
	if err != nil {
		t.Fatal(err)
	}
	account, err := svc.repo.CreditAccount(task.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != model.BillingStatusSettled || order.Quantity != 1 || order.CostQuantity != 1 || order.ActualAmountMicrocredits != 3333 || account.AvailableMicrocredits != available-3333 || account.ReservedMicrocredits != 0 {
		t.Fatalf("refunded fixed price order did not settle once: %#v %#v", order, account)
	}
}

func TestRunningHubTerminalRefundsOnlyConfirmedUpstreamFailure(t *testing.T) {
	for _, status := range []string{"FAILED", "CANCELLED", "CANCELED", "RUNNING", "SUCCESS", "UNKNOWN", ""} {
		for _, cancelled := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/context_cancelled=%t", status, cancelled), func(t *testing.T) {
				svc, db, task := newRunningHubBillingFixture(t, 3333, 2222, 1_000_000)
				if err := db.Create(&model.ApiCallLog{ID: newID(), UserID: task.UserID, TaskID: task.ID, BillingOrderID: task.BillingOrderID,
					Billable: true, RequestKind: "create", Status: model.ApiCallStatusSucceeded}).Error; err != nil {
					t.Fatal(err)
				}
				if status != "" {
					addRunningHubBillingPoll(t, db, task, fmt.Sprintf(`{"taskId":"rh-task","status":%q}`, status))
				}
				task.ProviderRequestID = ""
				var failure error = errors.New("upstream failure text includes timeout")
				if cancelled {
					failure = context.Canceled
				}
				_ = runningHubTerminalForTest(svc, task).handleExecutionFailure(task, failure, false, false)
				order, _ := svc.repo.BillingOrder(task.BillingOrderID)
				account, _ := svc.repo.CreditAccount(task.UserID)
				confirmed := status == "FAILED" || status == "CANCELLED" || status == "CANCELED"
				if confirmed {
					if order.Status != model.BillingStatusRefunded || account.AvailableMicrocredits != 1_000_000 || account.ReservedMicrocredits != 0 {
						t.Fatalf("confirmed failure not refunded: %#v, %#v", order, account)
					}
				} else if order.Status != model.BillingStatusUncertain || account.ReservedMicrocredits != 3333 {
					t.Fatalf("unknown/success status refunded: %#v, %#v", order, account)
				}
			})
		}
	}
}

func addRunningHubBillingPoll(t *testing.T, db *gorm.DB, task *model.Task, body string) {
	t.Helper()
	log := model.ApiCallLog{
		ID: newID(), UserID: task.UserID, TaskID: task.ID, BillingOrderID: task.BillingOrderID, ChannelID: "rh-channel",
		Capability: "video", RequestKind: "poll", Path: runninghub.QueryPath, Method: "POST", StatusCode: 200,
		Status: model.ApiCallStatusSucceeded, ResponseBody: SanitizeAPICallPayload([]byte(body), "application/json"),
	}
	if err := db.Create(&log).Error; err != nil {
		t.Fatal(err)
	}
}

func TestRunningHubBillingRejectsUnrelatedProviderTask(t *testing.T) {
	svc, _, task := newRunningHubBillingFixture(t, 3333, 2222, 1_000_000)
	if handled, err := svc.settleRunningHubRuntimeBilling(*task, "other-task"); !handled || err == nil {
		t.Fatalf("unrelated evidence settled: handled=%v err=%v", handled, err)
	}
	order, _ := svc.repo.BillingOrder(task.BillingOrderID)
	if order.Status != model.BillingStatusRunning || order.ActualAmountMicrocredits != 0 {
		t.Fatalf("invalid evidence changed billing: %#v", order)
	}
}

func TestRunningHubBillingAllowsFixedPriceAndRejectsOtherModesAndZeroPrice(t *testing.T) {
	for _, mode := range []string{"fixed_request", "per_second", "token", "zero"} {
		t.Run(mode, func(t *testing.T) {
			svc, db, _ := newRunningHubBillingFixture(t, 3333, 2222, 1_000_000)
			if err := db.AutoMigrate(&model.ChannelModel{}, &model.ChannelModelPriceTier{}); err != nil {
				t.Fatal(err)
			}
			channelModel := model.ChannelModel{ID: "rh-model", ChannelID: "rh-channel", ModelKey: runninghub.WorkflowID,
				Protocol: model.ChannelInterfaceRunningHubVideo, Capability: "video", Enabled: true, PriceConfigured: true}
			if err := db.Create(&channelModel).Error; err != nil {
				t.Fatal(err)
			}
			billingMode, salePrice := mode, int64(3333)
			if mode == "zero" {
				billingMode, salePrice = "fixed_request", 0
			}
			tier := model.ChannelModelPriceTier{ID: "rh-tier", ChannelModelID: channelModel.ID, SelectorJSON: `{}`, SelectorKey: "default",
				Enabled: true, PriceConfigured: true, BillingMode: billingMode, UnitPriceMicrocredits: salePrice}
			if err := db.Create(&tier).Error; err != nil {
				t.Fatal(err)
			}
			order, err := svc.newBillingOrderWithPriceTier("runtime-user", "new-task", "new-order", "rh-channel", runninghub.WorkflowID,
				"video", "canvas_video", 5, tokenBillingEstimate{}, tier.ID)
			if mode == "fixed_request" {
				if err != nil || order == nil || order.BillingMode != "fixed_request" || order.Quantity != 1 || order.AmountMicrocredits != salePrice {
					t.Fatalf("fixed RunningHub sale was not snapshotted per request: %#v, %v", order, err)
				}
			} else if err == nil || order != nil {
				t.Fatalf("invalid RunningHub sale mode accepted: %#v, %v", order, err)
			}
			var count int64
			if err := db.Model(&model.BillingOrder{}).Count(&count).Error; err != nil || count != 1 {
				t.Fatalf("rejected admission created an order: count=%d, %v", count, err)
			}
		})
	}
}

func TestRunningHubBillingAllowsUnifiedFixedPrice(t *testing.T) {
	svc, db, task := newRunningHubBillingFixture(t, 3333, 2222, 1_000_000)
	if err := db.AutoMigrate(&model.LogicalModel{}, &model.LogicalModelRevision{}, &model.LogicalModelRoute{}, &model.ChannelModel{}); err != nil {
		t.Fatal(err)
	}
	task.LogicalModelID, task.LogicalModelRevisionID, task.RouteID, task.ChannelModelID = "logical-rh", "revision-rh", "route-rh", "channel-rh"
	for _, row := range []any{
		&model.LogicalModel{ID: task.LogicalModelID, Enabled: true, Code: "rh-video", ActiveRevisionID: task.LogicalModelRevisionID, PricePolicy: "unified", BillingMode: "fixed_request", UnitPriceMicrocredits: 3333},
		&model.LogicalModelRevision{ID: task.LogicalModelRevisionID, LogicalModelID: task.LogicalModelID, Version: 1},
		&model.LogicalModelRoute{ID: task.RouteID, LogicalModelRevisionID: task.LogicalModelRevisionID, ChannelModelID: task.ChannelModelID},
		&model.ChannelModel{ID: task.ChannelModelID, Protocol: model.ChannelInterfaceRunningHubVideo, Enabled: true},
	} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	order, err := svc.newLogicalModelBillingOrder(task.UserID, task, map[string]any{"mode": "video", "config": map[string]any{"videoSeconds": "5"}})
	if err != nil || order == nil || order.BillingMode != "fixed_request" || order.Quantity != 1 || order.AmountMicrocredits != 3333 {
		t.Fatalf("unified fixed price was not snapshotted per request: %#v, %v", order, err)
	}
}

func TestRunningHubTerminalReadFailureCannotSettle(t *testing.T) {
	svc, _, task := newRunningHubBillingFixture(t, 3333, 2222, 1_000_000)
	terminal := runningHubTerminalForTest(svc, task)
	readErr := errors.New("read completed task failed")
	terminal.repo = &taskTerminalRepositoryStub{taskError: readErr}
	if err := terminal.handleSuccess(task); !errors.Is(err, readErr) {
		t.Fatalf("missing completed task settled: %v", err)
	}
	order, _ := svc.repo.BillingOrder(task.BillingOrderID)
	if order.Status != model.BillingStatusUncertain || order.ActualAmountMicrocredits != 0 {
		t.Fatalf("unreadable task settled unexpectedly: %#v", order)
	}
}
