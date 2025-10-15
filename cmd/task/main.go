package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"nova/internal/biz"
	"nova/internal/service"

	"google.golang.org/grpc/metadata"
)

type Runner struct {
	Handler map[string]func()
}

var (
	flagconf               string
	taskName               string
	startAtStr             string
	endAtStr               string
	offsetStr              string
	modelBillingStartAtStr string
	modelBillingEndAtStr   string
	modelBillingOffsetStr  string
)

func init() {
	time.Local, _ = time.LoadLocation("Asia/Shanghai")

	flag.StringVar(&flagconf, "conf", "../../config/config.dev.yaml", "config path, eg: -conf config.yaml")
	flag.StringVar(&taskName, "action", "modelBillings", "eg. cleanup, recycle, billRecoder")
	now := time.Now().Add(-time.Hour)
	flag.StringVar(&startAtStr, "startAt", now.Add(-time.Hour).Format(time.DateTime), "start at time, datetime format, eg. 2006-01-02 15:04:05")
	flag.StringVar(&endAtStr, "endAt", now.Format(time.DateTime), "start at time, datetime format, eg. 2006-01-02 15:04:05")
	flag.StringVar(&offsetStr, "offset", "10", "offset, unit minute, 0 <= offset <= 60, eg. 10")
	flag.StringVar(&modelBillingStartAtStr, "modelBillingStartAt", "", "model billing logs start at time, datetime format, eg. 2006-01-02 15:04:05")
	flag.StringVar(&modelBillingEndAtStr, "modelBillingEndAt", "", "model billing logs end at time, datetime format, eg. 2006-01-02 15:04:05")
	flag.StringVar(&modelBillingOffsetStr, "modelBillingOffset", "", " model billing offset, unit minute, 0 <= offset <= 60, eg. 10")
}

func main() {
	flag.Parse()
	ctx := context.Background()
	runner, cleanup, err := initExecutor(flagconf, ctx)
	if err != nil {
		panic(err)
	}
	defer cleanup()
	if task, ok := runner.Handler[taskName]; ok {
		task()
	} else {
		panic(fmt.Sprintf("task not found %s", taskName))
	}
}

func newExecutor(
	ctx context.Context,
	recycle *service.RecycleService,
	recycleStrategy *service.RecycleStrategyService,
	billRecord *service.BillRecordService,
	workspace *service.WorkspaceService,
	modelBilling *biz.ModelBillingUsecase,
) Runner {
	adminToken := os.Getenv("ADMIN_JWT_TOKEN")
	if adminToken != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "x-token", adminToken)
	}
	handler := make(map[string]func())
	handler["cleanup"] = func() {
		if err := recycle.RecycleResources(ctx); err != nil {
			panic(err)
		}
	}
	handler["recycle"] = func() {
		if err := recycleStrategy.RecycleResourcesByMonitor(ctx); err != nil {
			panic(err)
		}
	}
	handler["billRecoder"] = func() {
		startAt, err := time.ParseInLocation(time.DateTime, startAtStr, time.Local)
		if err != nil {
			panic(err)
		}
		endAt, err := time.ParseInLocation(time.DateTime, endAtStr, time.Local)
		if err != nil {
			panic(err)
		}
		offset, err := strconv.Atoi(offsetStr)
		if err != nil {
			panic(err)
		}
		if offset < 0 || offset > 60 {
			panic(fmt.Sprintf("offset must be between 0 and 60, got %d", offset))
		}

		if err := billRecord.RecordBilling(ctx, biz.RecordBillingParams{
			StartAt: startAt,
			EndAt:   endAt,
			Offset:  time.Duration(offset) * time.Minute,
		}); err != nil {
			panic(err)
		}
	}
	handler["fixWorkspaceResourcePoolAndQuota"] = func() {
		if err := workspace.FixWorkspaceResourcePoolAndQuota(ctx); err != nil {
			panic(err)
		}
	}
	handler["modelBillings"] = func() {
		timeNow, _ := time.ParseInLocation(time.DateTime, time.Now().Add(-time.Minute).Format(time.DateTime), time.Local)
		startAt := timeNow.Add(-time.Minute)
		if modelBillingStartAtStr != "" {
			startTime, err := time.ParseInLocation(time.DateTime, modelBillingStartAtStr, time.Local)
			if err != nil {
				panic(err)
			}
			startAt = startTime
		}

		endAt := timeNow
		if modelBillingEndAtStr != "" {
			endTime, err := time.ParseInLocation(time.DateTime, modelBillingEndAtStr, time.Local)
			if err != nil {
				panic(err)
			}
			endAt = endTime
		}

		offset := time.Duration(0) * time.Minute
		if modelBillingOffsetStr != "" {
			offsetNum, err := strconv.Atoi(modelBillingOffsetStr)
			if err != nil {
				panic(err)
			}
			offset = time.Duration(offsetNum) * time.Minute
		}

		if err := modelBilling.FetchLog(ctx, startAt, endAt, offset); err != nil {
			panic(err)
		}
	}
	return Runner{
		Handler: handler,
	}
}
