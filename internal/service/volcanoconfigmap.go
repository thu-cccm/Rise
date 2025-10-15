package service

import (
	"context"

	"nova/internal/biz"
	"nova/internal/kit"

	pb "nova/protos/nova/v1"

	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type VolcanoConfigmapService struct {
	volcanoConfigmap *biz.VolcanoConfigmapUsecase
	pb.UnimplementedVolcanoConfigmapServiceServer
}

func NewVolcanoConfigmapService(volcanoConfigmap *biz.VolcanoConfigmapUsecase) *VolcanoConfigmapService {
	return &VolcanoConfigmapService{
		volcanoConfigmap: volcanoConfigmap,
	}
}

//nolint:lll
var (
	keyDescriptionActions = map[string]string{
		"enqueue":  "Enqueue action负责通过一系列的过滤算法筛选出符合要求的待调度任务并将它们送入待调度队列。经过这个action，任务的状态将由pending变为inqueue。",
		"allocate": "Allocate action负责通过一系列的预选和优选算法筛选出最适合的节点。",
		"preempt":  "Preempt action负责根据优先级规则为同一队列中高优先级任务执行抢占调度。",
		"reclaim":  "Reclaim action负责当一个新的任务进入待调度队列，但集群资源已不能满足该任务所在队列的要求时，根据队列权重回收队列应得资源。",
		"backfill": "backfill action负责将处于pending状态的任务尽可能的调度下去以保证节点资源的最大化利用。",
	}
	keyDescriptionTierEnable = map[string]string{
		"enableJobOrder":      "是否开启任务排序",
		"enableHierarchy":     "是否开启层级共享",
		"enableJobReady":      "是否开启任务就绪",
		"enableJobPipelined":  "是否开启任务流水线",
		"enableTaskOrder":     "是否开启子任务排序",
		"enablePreemptable":   "是否开启可抢占",
		"enableReclaimable":   "是否开启可回收",
		"enablePreemptive":    "是否开启抢占",
		"enableQueueOrder":    "是否开启队列排序",
		"EnabledClusterOrder": "是否开启集群排序",
		"enablePredicate":     "是否开启条件判断",
		"enableBestNode":      "是否开启最佳节点选择",
		"enableNodeOrder":     "是否开启节点排序",
		"enableTargetJob":     "是否开启目标任务选择",
		"enableReservedNodes": "是否开启预留节点",
		"enableJobEnqueued":   "是否开启任务入队",
		"enabledVictim":       "是否开启受害者选择",
		"enableJobStarving":   "是否开启任务饥饿检测",
		"enabledOverused":     "是否开启资源超用检测",
		"enabledAllocatable":  "是否开启可分配资源",
	}
	keyDescriptionStrategyName = kit.MergeMap(map[string]string{
		"gang":        "gang plugin认为未处于ready状态（包括Binding、Bound、Running、Allocated、Succeed、Pipelined）的任务具有更高的优先级。它会检查假如驱逐某 些任务回收队列部分应得资源后，该任务所属的Job中任务的运行数量是否满足minAvailable的要求，以决定是否执行驱逐动作。",
		"conformance": "conformance plugin认为命名空间kube-system下的任务具有更高的优先级。这些任务不能被抢占。",
		"priority":    "priority plugin用于比较两个job或任务的优先级。它通过比较job.spec.priorityClassName来决定哪个job的优先级更高。对于两个任务，它会依次比较 task.priorityClassName、task.createTime、task.id in order来决定谁的优先级更高。",
	}, keyDescriptionTierEnable)
	keyDescriptionAlgorithmName = kit.MergeMap(map[string]string{
		"drf":         "drf plugin认为占用资源较少的任务具有更高的优先级。它会尝试计算已分配给抢占者和被抢占者的资源总量，并在抢占者资源资源份额更少时触发抢占行为。",
		"deviceshare": "deviceshare plugin用于开启gpu虚拟化(共享)",
		"nodeorder":   "nodeorder plugin通过一系列维度的打分算法，算出针对某个任务时所有的节点的得分情况。得分最高的节点被认为是针对该任务最合适的节点。",
		"predicates":  "predictions plugin通过一系列维度的评估算法，决定某个任务是否适合被绑定到某个节点。",
		"proportion":  "proportion调度算法是使用queue的概念，用来控制集群总资源的分配比例。",
		"binpack":     "binpack调度算法的目标是尽量把已有的节点填满（尽量不往空白节点分配）。",
	}, keyDescriptionTierEnable)
)

func (s *VolcanoConfigmapService) Create(ctx context.Context, req *pb.CreateVolcanoConfigmapReq) (*pb.VolcanoConfigmap, error) {
	vcm := &biz.VolcanoConfigmap{}

	pluginStrategy := []biz.VolcanoConfigmapTierPlugin{}
	pluginAlgorithm := []biz.VolcanoConfigmapTierPlugin{}
	if err := copier.CopyWithOption(
		&pluginStrategy,
		req.GetStrategy(),
		multiConverterOption(mapValueToMapConverter()),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	if err := copier.CopyWithOption(
		&pluginAlgorithm,
		req.GetAlgorithm(),
		multiConverterOption(mapValueToMapConverter()),
	); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	if err := copier.Copy(vcm, req); err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}
	vcm.Tiers = []biz.VolcanoConfigmapTier{
		{Plugins: pluginStrategy},
		{Plugins: pluginAlgorithm},
	}

	vcm, err := s.volcanoConfigmap.Create(ctx, vcm)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result, err := s.bizToPb(vcm)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *VolcanoConfigmapService) Enabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("Invalid uuid")
	}

	err = s.volcanoConfigmap.Enabled(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Empty{}, nil
}

func (s *VolcanoConfigmapService) Disabled(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("Invalid uuid")
	}

	err = s.volcanoConfigmap.Disabled(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Empty{}, nil
}

func (s *VolcanoConfigmapService) Detail(ctx context.Context, req *pb.UUID) (*pb.VolcanoConfigmap, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("Invalid uuid")
	}
	vcm, err := s.volcanoConfigmap.Detail(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result, err := s.bizToPb(vcm)
	if err != nil {
		return nil, pb.ErrorTransformError(err.Error())
	}

	return result, nil
}

func (s *VolcanoConfigmapService) Search(
	ctx context.Context,
	req *pb.VolcanoConfigmapReq,
) (*pb.VolcanoConfigmaps, error) {
	params := &biz.ListVolcanoConfigmapParams{IsTemplate: &wrappers.BoolValue{Value: false}}
	if req.GetFilters() != nil {
		if err := copier.Copy(params, req.GetFilters()); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}
	page := &kit.PageRequest{}
	apiToPageRequest(page, req.GetPageRequest())

	volcanoConfigmaps, err := s.volcanoConfigmap.List(ctx, params, page)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.VolcanoConfigmaps{
		List: make([]*pb.VolcanoConfigmap, len(volcanoConfigmaps)),
	}
	for i, vcm := range volcanoConfigmaps {
		result.List[i], err = s.bizToPb(vcm)
		if err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	return result, nil
}

func (s *VolcanoConfigmapService) TotalCount(ctx context.Context, req *pb.VolcanoConfigmapFilters) (*pb.Total, error) {
	params := &biz.ListVolcanoConfigmapParams{IsTemplate: &wrappers.BoolValue{Value: false}}
	if req != nil {
		if err := copier.Copy(params, req); err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	total, err := s.volcanoConfigmap.Total(ctx, params)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Total{Total: int64(total)}, nil
}

func (s *VolcanoConfigmapService) ListTemplates(ctx context.Context, _ *pb.Empty) (*pb.VolcanoConfigmaps, error) {
	volcanoConfigmaps, err := s.volcanoConfigmap.List(
		ctx,
		&biz.ListVolcanoConfigmapParams{IsTemplate: &wrappers.BoolValue{Value: true}},
		nil,
	)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	result := &pb.VolcanoConfigmaps{
		List: make([]*pb.VolcanoConfigmap, len(volcanoConfigmaps)),
	}
	for i, vcm := range volcanoConfigmaps {
		result.List[i], err = s.bizToPb(vcm)
		if err != nil {
			return nil, pb.ErrorTransformError(err.Error())
		}
	}

	return result, nil
}

func (s *VolcanoConfigmapService) Delete(ctx context.Context, req *pb.UUID) (*pb.Empty, error) {
	uuid, err := uuid.Parse(req.GetUuid())
	if err != nil {
		return nil, pb.ErrorInvalidArgument("Invalid uuid")
	}

	err = s.volcanoConfigmap.Delete(ctx, uuid)
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}

	return &pb.Empty{}, nil
}

func (s *VolcanoConfigmapService) KeyDescription(
	ctx context.Context,
	_ *pb.Empty,
) (*pb.VolcanoConfigmapKeyDescription, error) {
	return &pb.VolcanoConfigmapKeyDescription{
		Actions:   keyDescriptionActions,
		Strategy:  keyDescriptionStrategyName,
		Algorithm: keyDescriptionAlgorithmName,
	}, nil
}

func (s *VolcanoConfigmapService) Exist(ctx context.Context, req *pb.ExistVolcanoConfigmapReq) (*pb.ExistVolcanoConfigmapResp, error) {
	if req == nil {
		return nil, pb.ErrorInvalidArgument("request is nil")
	}

	exist, err := s.volcanoConfigmap.Exist(ctx, &biz.ExistVolcanoConfigmapParams{Name: req.GetName(), Namespace: req.GetNamespace()})
	if err != nil {
		return nil, pb.ErrorDomainError(err.Error())
	}
	return &pb.ExistVolcanoConfigmapResp{Exist: exist}, nil
}

func (s *VolcanoConfigmapService) bizToPb(vcm *biz.VolcanoConfigmap) (*pb.VolcanoConfigmap, error) {
	result := &pb.VolcanoConfigmap{}

	if err := copier.CopyWithOption(result, vcm, timeToStrOption()); err != nil {
		return nil, err
	}
	if err := copier.CopyWithOption(
		&result.Strategy,
		vcm.Tiers[0].Plugins,
		multiConverterOption(mapToMapValueConverter()),
	); err != nil {
		return nil, err
	}
	if err := copier.CopyWithOption(
		&result.Algorithm,
		vcm.Tiers[1].Plugins,
		multiConverterOption(mapToMapValueConverter()),
	); err != nil {
		return nil, err
	}

	return result, nil
}
