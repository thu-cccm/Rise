package kit

import (
	"context"
	"errors"

	aucv1 "nova/protos/auc/v1"
)

// nova的分页参数转化为auc的分页参数
func ConvertPageRequest(ctx context.Context, page *PageRequest) (*aucv1.PageRequest, error) {
	pageNo, ok := page.GetPageNo()
	if !ok {
		return nil, errors.New("pageNo is required")
	}
	return &aucv1.PageRequest{
		PageSize:  int64(page.PageSize),
		Sort:      aucv1.PageRequest_Sort(page.Sort),
		SortField: page.SortField,
		Way: &aucv1.PageRequest_PageNo{
			PageNo: int64(pageNo),
		},
	}, nil
}
