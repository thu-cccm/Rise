package biz

import (
	"context"
	"strings"
	"time"

	"nova/internal/kit"

	"github.com/golang/protobuf/ptypes/wrappers"
)

type StatusCondition struct {
	ID                 int64     `json:"id"`
	OwnerType          string    `json:"ownerType"`
	OwnerUUID          string    `json:"ownerUUID"`
	Status             string    `json:"status"`
	StatusText         string    `json:"statusText"`
	Message            string    `json:"message"`
	LastTransitionTime time.Time `json:"lastTransitionTime"`
}

type ListStatusConditionParams struct {
	OwnerType *wrappers.StringValue
	OwnerUUID *wrappers.StringValue
}

type StatusConditionRepo interface {
	Create(ctx context.Context, condition *StatusCondition) (*StatusCondition, error)
	List(ctx context.Context, params *ListStatusConditionParams, page *kit.PageRequest) ([]*StatusCondition, error)
	Total(ctx context.Context, params *ListStatusConditionParams) (int, error)
}

type StatusConditionUsecase struct {
	repo     StatusConditionRepo
	instance InstanceRepo
	job      TrainingJobRepo
}

func NewStatusConditionUsecase(
	repo StatusConditionRepo,
	instance InstanceRepo,
	job TrainingJobRepo,
) *StatusConditionUsecase {
	return &StatusConditionUsecase{
		repo:     repo,
		instance: instance,
		job:      job,
	}
}

func (r *StatusConditionUsecase) Create(ctx context.Context, condition *StatusCondition) (*StatusCondition, error) {
	return r.repo.Create(ctx, condition)
}

func (r *StatusConditionUsecase) List(ctx context.Context, params *ListStatusConditionParams, page *kit.PageRequest) ([]*StatusCondition, error) {
	var conditions []*StatusCondition
	if params.OwnerType == nil || params.OwnerUUID == nil {
		return conditions, nil
	}
	params.OwnerType.Value = strings.ToLower(params.OwnerType.Value)
	return r.repo.List(ctx, &ListStatusConditionParams{
		OwnerType: params.OwnerType,
		OwnerUUID: params.OwnerUUID,
	}, page)
}

func (r *StatusConditionUsecase) Total(ctx context.Context, params *ListStatusConditionParams) (int, error) {
	if params.OwnerType == nil || params.OwnerUUID == nil {
		return 0, nil
	}
	params.OwnerType.Value = strings.ToLower(params.OwnerType.Value)
	return r.repo.Total(ctx, params)
}
