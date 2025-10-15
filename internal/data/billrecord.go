package data

import (
	"context"
	"errors"
	"slices"
	"time"

	"nova/internal/biz"
	"nova/internal/data/ent"
	"nova/internal/data/ent/billrecord"
	"nova/internal/kit"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/jinzhu/copier"
)

type billRecordRepo struct {
	data *Data
	log  *log.Helper
}

func NewBillRecordRepo(data *Data, logger log.Logger) biz.BillRecordRepo {
	return &billRecordRepo{
		data: data,
		log:  kit.LogHelper(logger),
	}
}

func (r *billRecordRepo) Create(ctx context.Context, billRecord *biz.BillRecord) error {
	return r.data.db.BillRecord.
		Create().
		SetUUID(billRecord.UUID).
		SetObjectType(billRecord.ObjectType).
		SetObjectName(billRecord.ObjectName).
		SetObjectTaskName(billRecord.ObjectTaskName).
		SetObjectUUID(billRecord.ObjectUUID).
		SetFlavorID(billRecord.FlavorID).
		SetCPUAmount(billRecord.CPUAmount).
		SetAllocatedCPU(billRecord.AllocatedCPU).
		SetMemoryAmount(billRecord.MemoryAmount).
		SetAllocatedMemory(billRecord.AllocatedMemory).
		SetGpuAmount(billRecord.GPUAmount).
		SetAllocatedGpuCardManufacturer(billRecord.AllocatedGPUCardManufacturer).
		SetAllocatedGpuCardType(billRecord.AllocatedGPUCardType).
		SetAllocatedGpuCores(billRecord.AllocatedGPUCores).
		SetAllocatedGpuMemory(billRecord.AllocatedGPUMemory).
		SetAllocatedGpuCount(billRecord.AllocatedGPUCount).
		SetTotalAmount(billRecord.CPUAmount + billRecord.MemoryAmount + billRecord.GPUAmount).
		SetWorkspaceName(billRecord.WorkspaceName).
		SetNamespace(billRecord.Namespace).
		SetCreator(billRecord.Creator).
		OnConflictColumns(billrecord.FieldUUID).
		DoNothing().
		Exec(ctx)
}

func (r *billRecordRepo) CreateBatch(ctx context.Context, billRecords []*biz.BillRecord) error {
	return r.data.db.BillRecord.CreateBulk(kit.MapFunc(billRecords, func(billRecord *biz.BillRecord) *ent.BillRecordCreate {
		return r.data.db.BillRecord.
			Create().
			SetUUID(billRecord.UUID).
			SetObjectType(billRecord.ObjectType).
			SetObjectName(billRecord.ObjectName).
			SetObjectTaskName(billRecord.ObjectTaskName).
			SetObjectUUID(billRecord.ObjectUUID).
			SetFlavorID(billRecord.FlavorID).
			SetCPUAmount(billRecord.CPUAmount).
			SetAllocatedCPU(billRecord.AllocatedCPU).
			SetMemoryAmount(billRecord.MemoryAmount).
			SetAllocatedMemory(billRecord.AllocatedMemory).
			SetGpuAmount(billRecord.GPUAmount).
			SetAllocatedGpuCardManufacturer(billRecord.AllocatedGPUCardManufacturer).
			SetAllocatedGpuCardType(billRecord.AllocatedGPUCardType).
			SetAllocatedGpuCores(billRecord.AllocatedGPUCores).
			SetAllocatedGpuMemory(billRecord.AllocatedGPUMemory).
			SetAllocatedGpuCount(billRecord.AllocatedGPUCount).
			SetTotalAmount(billRecord.CPUAmount + billRecord.MemoryAmount + billRecord.GPUAmount).
			SetWorkspaceName(billRecord.WorkspaceName).
			SetNamespace(billRecord.Namespace).
			SetCreator(billRecord.Creator).
			SetCreatedAt(billRecord.CreatedAt).
			SetStatisDate(billRecord.CreatedAt.Format(time.DateOnly)).
			SetStatisMonth(billRecord.CreatedAt.Format("2006-01"))
	})...).
		OnConflictColumns(billrecord.FieldUUID).
		DoNothing().
		Exec(ctx)
}

func (r *billRecordRepo) Total(ctx context.Context, params *biz.ListBillRecordParams) (int, error) {
	query := r.data.db.BillRecord.Query()
	return r.applyFilters(query, params).Count(ctx)
}

func (r *billRecordRepo) List(
	ctx context.Context, params *biz.ListBillRecordParams, page *kit.PageRequest,
) ([]*biz.BillRecord, error) {
	list, err := r.buildQuery(params, page).All(ctx)
	if err != nil {
		return nil, err
	}

	billRecords := make([]*biz.BillRecord, len(list))
	if err := copier.Copy(&billRecords, list); err != nil {
		return nil, err
	}

	return billRecords, nil
}

func (r *billRecordRepo) buildQuery(p *biz.ListBillRecordParams, page *kit.PageRequest) *ent.BillRecordQuery {
	query := r.data.db.BillRecord.Query()
	query = r.applyFilters(query, p)

	applyPagination(query, page, billrecord.Columns)

	return query
}

func (r *billRecordRepo) applyFilters(query *ent.BillRecordQuery, p *biz.ListBillRecordParams) *ent.BillRecordQuery {
	if p.CreatedAtBegin != nil {
		at, err := time.ParseInLocation(time.RFC3339, p.CreatedAtBegin.GetValue(), time.Local)
		if err != nil {
			r.log.Error("createdAtBegin parse error", err)
		} else {
			query.Where(billrecord.CreatedAtGTE(at))
		}
	}
	if p.CreatedAtEnd != nil {
		at, err := time.ParseInLocation(time.RFC3339, p.CreatedAtEnd.GetValue(), time.Local)
		if err != nil {
			r.log.Error("createdAtEnd parse error", err)
		} else {
			query.Where(billrecord.CreatedAtLTE(at))
		}
	}

	if p.WorkspaceName != nil {
		query.Where(billrecord.WorkspaceName(p.WorkspaceName.GetValue()))
	}
	if p.Namespace != nil {
		query.Where(billrecord.Namespace(p.Namespace.GetValue()))
	}
	return query
}

func (r *billRecordRepo) AggregateTotal(
	ctx context.Context,
	params *biz.AggregateBillRecordBaseParams,
) (int, error) {
	return r.data.db.BillRecord.Query().Modify(
		func(selector *sql.Selector) {
			subSelector := selector.Clone()
			_, groupBy := r.levelColumnsAndGroupBy(params.Level)
			subSelector.Select(groupBy).GroupBy(groupBy)
			r.applyAggregateBaseFilters(subSelector, params)
			selector.From(subSelector)
		}).
		Aggregate(ent.Count()).
		Int(ctx)
}

func (r *billRecordRepo) AggregateList(
	ctx context.Context,
	params *biz.AggregateBillRecordBaseParams,
	page *kit.PageRequest,
) ([]*biz.BillRecord, error) {
	return r.sqlToRecords(ctx, func(selector *sql.Selector) {
		columns, groupBy := r.levelColumnsAndGroupBy(params.Level)
		columns = slices.Concat(columns, r.amountColumns())

		subSelector := selector.Clone()
		allocatedSubColumns, allocatedColumns := r.allocatedColumns()
		subSelector.
			Select(allocatedSubColumns...).
			AppendSelect(columns...).
			GroupBy(groupBy, billrecord.FieldObjectUUID)
		r.applyAggregateBaseFilters(subSelector, params)

		selector.
			Select(allocatedColumns...).
			AppendSelect(columns...).
			From(subSelector).
			GroupBy(groupBy)

		applyPaginationWithOptions(
			selector,
			page,
			paginationOption{NoUseDefaultOrder: true, ValidColumns: slices.Concat(allocatedColumns, columns)},
		)
	})
}

func (r *billRecordRepo) TopN(ctx context.Context, params *biz.AggregateBillRecordBaseParams, topN int64) ([]*biz.BillRecord, error) {
	return r.sqlToRecords(ctx, func(selector *sql.Selector) {
		columns, groupBy := r.levelColumnsAndGroupBy(params.Level)

		selector.Select(r.amountColumns()...).AppendSelect(columns...).GroupBy(groupBy)
		r.applyAggregateBaseFilters(selector, params)

		selector.OrderBy(sql.Desc(r.resourceOrderBy(params.Resource)))
		if topN > 0 {
			selector.Limit(int(topN))
		}
	})
}

func (r *billRecordRepo) ResourceAmounts(ctx context.Context, params *biz.AggregateBillRecordBaseParams) ([]*biz.BillRecord, error) {
	return r.sqlToRecords(ctx, func(selector *sql.Selector) {
		selector.Select(r.amountColumns()...)
		r.applyAggregateBaseFilters(selector, params)
	})
}

func (r *billRecordRepo) TimelineAggregate(ctx context.Context, vo *biz.TimelineAggregateVO) ([]*biz.BillRecord, error) {
	var sqlExpr func(s *sql.Selector)
	switch vo.Target {
	case biz.BillRecordTimelineTargetAmount:
		sqlExpr = func(selector *sql.Selector) {
			columns, groupBy := r.levelColumnsAndGroupBy(vo.Level)
			timelineUnitColumn := r.timelineUintColumn(vo.TimelineUnit)

			selector.
				Select(r.amountColumns()...).
				AppendSelect(columns...).
				AppendSelect(timelineUnitColumn).
				GroupBy(groupBy, timelineUnitColumn)

			r.applyTimelineFilters(selector, vo)

			selector.OrderBy(groupBy, timelineUnitColumn)
		}
	case biz.BillRecordTimelineTargetAllocated:
		sqlExpr = func(selector *sql.Selector) {
			columns, groupBy := r.levelColumnsAndGroupBy(vo.Level)
			timelineUnitColumn := r.timelineUintColumn(vo.TimelineUnit)

			subSelector := selector.Clone()
			allocatedSubColumns, allocatedColumns := r.allocatedColumns()
			subSelector.
				Select(allocatedSubColumns...).
				AppendSelect(columns...).
				AppendSelect(timelineUnitColumn).
				GroupBy(groupBy, timelineUnitColumn, billrecord.FieldObjectUUID)
			r.applyTimelineFilters(subSelector, vo)

			selector.
				Select(allocatedColumns...).
				AppendSelect(columns...).
				AppendSelect(timelineUnitColumn).
				From(subSelector).
				GroupBy(groupBy, timelineUnitColumn)

			selector.OrderBy(groupBy, timelineUnitColumn)
		}
	default:
		return nil, errors.New("unsupported timeline aggregate target")
	}

	return r.sqlToRecords(ctx, sqlExpr)
}

func (r *billRecordRepo) sqlToRecords(ctx context.Context, sql func(s *sql.Selector)) ([]*biz.BillRecord, error) {
	ents := make([]*ent.BillRecord, 0)
	err := r.data.db.BillRecord.Query().
		Modify(sql).
		Scan(ctx, &ents)
	if err != nil {
		return nil, err
	}

	list := make([]*biz.BillRecord, len(ents))
	if err := copier.Copy(&list, ents); err != nil {
		return nil, err
	}

	return list, nil
}

func (r *billRecordRepo) amountColumns() (subQueryColumns []string) {
	return []string{
		sql.As(sql.Sum(billrecord.FieldCPUAmount), billrecord.FieldCPUAmount),
		sql.As(sql.Sum(billrecord.FieldMemoryAmount), billrecord.FieldMemoryAmount),
		sql.As(sql.Sum(billrecord.FieldGpuAmount), billrecord.FieldGpuAmount),
		sql.As(sql.Sum(billrecord.FieldTotalAmount), billrecord.FieldTotalAmount),
	}
}

func (r *billRecordRepo) allocatedColumns() (subQueryColumns []string, columns []string) {
	return []string{
			sql.As(sql.Max(billrecord.FieldAllocatedCPU), billrecord.FieldAllocatedCPU),
			sql.As(sql.Max(billrecord.FieldAllocatedMemory), billrecord.FieldAllocatedMemory),
			sql.As(sql.Max(billrecord.FieldAllocatedGpuCores), billrecord.FieldAllocatedGpuCores),
			sql.As(sql.Max(billrecord.FieldAllocatedGpuMemory), billrecord.FieldAllocatedGpuMemory),
			sql.As(sql.Max(billrecord.FieldAllocatedGpuCount), billrecord.FieldAllocatedGpuCount),
		}, []string{
			sql.As(sql.Max(billrecord.FieldAllocatedCPU), billrecord.FieldAllocatedCPU),
			sql.As(sql.Max(billrecord.FieldAllocatedMemory), billrecord.FieldAllocatedMemory),
			sql.As(sql.Max(billrecord.FieldAllocatedGpuCores), billrecord.FieldAllocatedGpuCores),
			sql.As(sql.Max(billrecord.FieldAllocatedGpuMemory), billrecord.FieldAllocatedGpuMemory),
			sql.As(sql.Max(billrecord.FieldAllocatedGpuCount), billrecord.FieldAllocatedGpuCount),
		}
}

func (r *billRecordRepo) levelColumnsAndGroupBy(level biz.BillRecordLevel) (columns []string, groupBy string) {
	if level == biz.BillRecordLevelSystem {
		return []string{
			billrecord.FieldWorkspaceName,
			sql.As(sql.Max(billrecord.FieldCreator), billrecord.FieldCreator),
		}, billrecord.FieldWorkspaceName
	} else if level == biz.BillRecordLevelWorkspace {
		return []string{
			billrecord.FieldNamespace,
			sql.As(sql.Max(billrecord.FieldCreator), billrecord.FieldCreator),
		}, billrecord.FieldNamespace
	} else if level == biz.BillRecordLevelNamespace {
		return []string{
			sql.As(sql.Max(billrecord.FieldAllocatedGpuCardManufacturer), billrecord.FieldAllocatedGpuCardManufacturer),
			sql.As(sql.Max(billrecord.FieldAllocatedGpuCardType), billrecord.FieldAllocatedGpuCardType),
			sql.As(sql.Max(billrecord.FieldObjectType), billrecord.FieldObjectType),
			sql.As(sql.Max(billrecord.FieldObjectName), billrecord.FieldObjectName),
			sql.As(sql.Max(billrecord.FieldObjectTaskName), billrecord.FieldObjectTaskName),
			sql.As(sql.Max(billrecord.FieldCreator), billrecord.FieldCreator),
			billrecord.FieldObjectUUID,
		}, billrecord.FieldObjectUUID
	}

	return nil, ""
}

func (r *billRecordRepo) resourceOrderBy(resource biz.BillingResource) string {
	if resource == biz.BillingResourceCPU {
		return billrecord.FieldCPUAmount
	} else if resource == biz.BillingResourceMemory {
		return billrecord.FieldMemoryAmount
	} else if resource == biz.BillingResourceGPU {
		return billrecord.FieldGpuAmount
	}

	return billrecord.FieldTotalAmount
}

func (r *billRecordRepo) timelineUintColumn(timelineUint biz.BillRecordTimelineUnit) string {
	switch timelineUint {
	case biz.BillRecordTimelineUnitDate:
		return billrecord.FieldStatisDate
	case biz.BillRecordTimelineUnitMonth:
		return billrecord.FieldStatisMonth
	}

	return ""
}

func (r *billRecordRepo) applyAggregateBaseFilters(s *sql.Selector, p *biz.AggregateBillRecordBaseParams) {
	if !p.CreatedAtBegin.IsZero() {
		billrecord.CreatedAtGTE(p.CreatedAtBegin)(s)
	}
	if !p.CreatedAtEnd.IsZero() {
		billrecord.CreatedAtLTE(p.CreatedAtEnd)(s)
	}
	if p.WorkspaceName != "" {
		billrecord.WorkspaceName(p.WorkspaceName)(s)
	}
	if p.Namespace != "" {
		billrecord.Namespace(p.Namespace)(s)
	}
	if p.ObjectName != "" {
		billrecord.ObjectName(p.ObjectName)(s)
	}
	if p.ObjectTaskName != "" {
		billrecord.ObjectTaskName(p.ObjectTaskName)(s)
	}
	if p.ObjectType != "" {
		billrecord.ObjectType(p.ObjectType)(s)
	}
	if p.WorkspaceNameLike != "" {
		billrecord.WorkspaceNameContains(p.WorkspaceNameLike)(s)
	}
	if p.NamespaceLike != "" {
		billrecord.NamespaceContains(p.NamespaceLike)(s)
	}
	if p.ObjectNameLike != "" {
		billrecord.ObjectNameContains(p.ObjectNameLike)(s)
	}
	if p.ObjectTaskNameLike != "" {
		billrecord.ObjectTaskNameContains(p.ObjectTaskNameLike)(s)
	}
	if p.Creator != "" {
		billrecord.Creator(p.Creator)(s)
	}
}

func (r *billRecordRepo) applyTimelineFilters(s *sql.Selector, p *biz.TimelineAggregateVO) {
	if !p.CreatedAtBegin.IsZero() {
		billrecord.CreatedAtGTE(p.CreatedAtBegin)(s)
	}
	if !p.CreatedAtEnd.IsZero() {
		billrecord.CreatedAtLTE(p.CreatedAtEnd)(s)
	}

	if len(p.WorkspaceNames) > 0 {
		billrecord.WorkspaceNameIn(p.WorkspaceNames...)(s)
	}

	if p.WorkspaceName != "" {
		billrecord.WorkspaceName(p.WorkspaceName)(s)
	}
	if len(p.Namespaces) > 0 {
		billrecord.NamespaceIn(p.Namespaces...)(s)
	}
	if p.Creator != "" {
		billrecord.Creator(p.Creator)(s)
	}
}
