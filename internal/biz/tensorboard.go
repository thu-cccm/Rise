package biz

type TensorboardVO struct {
	UUIDs            []string `validate:"required,gt=0,dive,required,uuid"`
	Creator          string   `validate:"required"`
	HTTPServerDomain string   `validate:"required,domain"`
}
