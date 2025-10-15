package biz

import "time"

type OnceSchedule struct {
	After time.Duration `validate:"excluded_with=At"`
	At    time.Time     `validate:"excluded_with=After"`
}

func (s *OnceSchedule) IsZero() bool {
	return s.After == 0 && s.At.IsZero()
}

type PodOnceSchedule struct {
	Stop   OnceSchedule
	Delete OnceSchedule
}
