package rpc

import (
	"context"

	auc "nova/protos/auc/v1"
)

type IAuditLogSender interface {
	SendAuditLog(ctx context.Context, operatorItem, operatorModule, operatorDetail string, success bool) error
}

type AuditLogSender struct {
	rpc IRpcClient
}

func NewAuditLogSender(rpc IRpcClient) IAuditLogSender {
	return &AuditLogSender{rpc: rpc}
}

// operatorItem 操作项, operatorModule 操作模块, operatorDetail 操作详情， success 操作是否成功
func (s *AuditLogSender) SendAuditLog(ctx context.Context, operatorItem, operatorModule, operatorDetail string, success bool) error {
	cli, err := s.rpc.AuditLogClient()
	if err != nil {
		return err
	}

	responseCode := "200"
	if !success {
		responseCode = "500"
	}
	_, err = cli.CreateForSystemAdmin(ctx, &auc.CreateAuditLogForSystemAdminParam{
		APIName:       operatorItem,
		APIModule:     operatorModule,
		RequestParams: "{}",
		RequestBody:   operatorDetail,
		ResponseCode:  responseCode,
		Ip:            "127.0.0.1",
	})
	return err
}
