package service

import (
	"context"
	"fmt"
	"time"

	"nova/internal/biz"
	"nova/internal/constant"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/jinzhu/copier"
)

type EventService struct {
	usecase *biz.EventUsecase
	pb.UnimplementedEventServiceServer
}

func NewEventService(usecase *biz.EventUsecase) *EventService {
	return &EventService{
		usecase: usecase,
	}
}

func (s *EventService) toEvent(k8sEvent *pb.K8SEvent) *biz.Event {
	component := k8sEvent.Source.Component
	if k8sEvent.Source.Component == "" {
		component = k8sEvent.ReportingComponent
	}
	firstTimestamp := k8sEvent.FirstTimestamp.AsTime()
	lastTimestamp := k8sEvent.LastTimestamp.AsTime()
	if firstTimestamp.Equal(time.Unix(0, 0)) {
		firstTimestamp = k8sEvent.Metadata.CreationTimestamp.AsTime()
	}
	if lastTimestamp.Equal(time.Unix(0, 0)) {
		lastTimestamp = k8sEvent.Metadata.CreationTimestamp.AsTime()
	}
	count := k8sEvent.Count
	if count == 0 {
		count = 1
	}
	event := &biz.Event{
		UUID:            k8sEvent.Metadata.Uid,
		ObjectKind:      k8sEvent.InvolvedObject.Kind,
		ObjectName:      k8sEvent.InvolvedObject.Name,
		Count:           count,
		Type:            k8sEvent.Type,
		SourceComponent: component,
		Reason:          k8sEvent.Reason,
		Message:         k8sEvent.Message,
		FirstTimestamp:  firstTimestamp.Local(),
		LastTimestamp:   lastTimestamp.Local(),
	}
	switch event.ObjectKind {
	case "Pod", "HorizontalPodAutoscaler", "CronJob":
		taskType, uuidp := constant.PodNameToTaskType(event.ObjectName)
		if taskType == "" {
			fmt.Println("输入字符串格式不正确")
			return event
		}
		event.OwnerType = string(taskType)
		event.OwnerUUID = uuidp.String()
	}
	return event
}

func (s *EventService) Webhook(ctx context.Context, req *pb.K8SEvent) (*pb.Empty, error) {
	if err := s.usecase.Upsert(ctx, s.toEvent(req)); err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.Empty{}, nil
}

func (s *EventService) TotalCount(ctx context.Context, req *pb.EventFilters) (*pb.Total, error) {
	params := &biz.ListEventParams{}
	if err := copier.Copy(params, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	total, err := s.usecase.Total(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *EventService) List(ctx context.Context, req *pb.ListEventReq) (*pb.Events, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	if req.GetFilters() == nil {
		return nil, pb.ErrorInvalidArgument("filters is empty")
	}

	params := &biz.ListEventParams{}
	if err := copier.Copy(params, req.GetFilters()); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())
	events, err := s.usecase.List(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.Events{}
	if err := copier.CopyWithOption(
		&result.List,
		events,
		multiConverterOption(timeToStrConverter()),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *EventService) ListObjectKinds(ctx context.Context, req *pb.ListObjectKindsReq) (*pb.ListObjectKindsResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	params := &biz.ListObjectKindsParams{
		OwnerType: req.GetOwnerType(),
		OwnerUUID: req.GetOwnerUUID(),
	}
	objectKinds, err := s.usecase.ListObjectKinds(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.ListObjectKindsResp{}
	if err := copier.Copy(&result.ObjectKinds, objectKinds); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}

func (s *EventService) ListObjectNames(ctx context.Context, req *pb.ListObjectNamesReq) (*pb.ListObjectNamesResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	params := &biz.ListObjectNamesParams{
		OwnerType:  req.GetOwnerType(),
		OwnerUUID:  req.GetOwnerUUID(),
		ObjectKind: req.GetObjectKind(),
	}
	objectNames, err := s.usecase.ListObjectNames(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.ListObjectNamesResp{
		ObjectNames: objectNames,
	}
	return result, nil
}

func (s *EventService) ListReasons(ctx context.Context, req *pb.ListReasonsReq) (*pb.ListReasonsResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("InvalidArgument")
	}
	params := &biz.ListReasonsParams{
		OwnerType:  req.GetOwnerType(),
		OwnerUUID:  req.GetOwnerUUID(),
		ObjectKind: req.GetObjectKind(),
		ObjectName: req.GetObjectName(),
	}
	reasons, err := s.usecase.ListReasons(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	result := &pb.ListReasonsResp{}
	if err := copier.Copy(&result.Reasons, reasons); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	return result, nil
}
