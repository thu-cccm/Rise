package biz

import (
	"time"

	"github.com/google/uuid"
)

type InferenceVersion struct {
	ID          int64
	UUID        uuid.UUID
	Version     int64
	InferenceID int64

	Values string
	Tags   []*KeyValue

	IsDeleted bool

	FlavorID   int64
	FlavorUUID uuid.UUID
	ImageID    int64
	ImageUUID  uuid.UUID
	ModelID    int64
	ModelUUID  uuid.UUID

	AuthScope          string
	AuthWorkspaceUsers []*WorkspaceUser

	CreatedAt time.Time
	UpdatedAt time.Time

	Edges InferenceVersionEdges
}

type InferenceVersionEdges struct {
	Flavor       *Flavor
	Image        *Image
	DataStorages []*DataStorage
	Model        *Model
	Inference    *Inference
}
