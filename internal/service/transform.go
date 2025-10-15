package service

import (
	"encoding/json"
	"errors"
	"slices"
	"time"

	"nova/internal/kit"

	v1 "nova/protos/nova/v1"

	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"google.golang.org/protobuf/types/known/structpb"
)

func Copy(toValue interface{}, fromValue interface{}) error {
	return copier.CopyWithOption(toValue, fromValue, copier.Option{
		IgnoreEmpty: true,
		Converters: slices.Concat(
			strToUUIDConverters(),
			wrappersToTypeConverters(),
		),
	})
}

func apiToPageRequest(to *kit.PageRequest, from *v1.PageRequest) {
	to.PageSize = int(from.GetPageSize())
	to.Sort = kit.PageRequest_Sort(from.GetSort())
	to.SortField = from.GetSortField()
	if x, ok := from.GetWay().(*v1.PageRequest_CursorID); ok {
		to.Way = &kit.PageRequest_CursorID{CursorID: int(x.CursorID)}
	}
	if x, ok := from.GetWay().(*v1.PageRequest_PageNo); ok {
		to.Way = &kit.PageRequest_PageNo{PageNo: int(x.PageNo)}
	}
}

func scheduleOption(d time.Duration) copier.Option {
	return multiConverterOption(strToTimeConverter(), int64ToDurationConverter(d))
}

func strTotimeOption() copier.Option {
	return multiConverterOption(strToTimeConverter())
}

func timeToStrOption() copier.Option {
	return multiConverterOption(timeToStrConverter())
}

func multiConverterOption(converters ...copier.TypeConverter) copier.Option {
	return copier.Option{
		Converters: converters,
	}
}

func int64ToDurationConverter(d time.Duration) copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: int64(0),
		DstType: time.Duration(0),
		Fn: func(src interface{}) (interface{}, error) {
			s, ok := src.(int64)
			if !ok {
				return nil, errors.New("src type :int64 not matching")
			}
			if s == 0 {
				return nil, nil
			}
			return time.Duration(s) * d, nil
		},
	}
}

func durationToInt64Converter(d time.Duration) copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: time.Duration(0),
		DstType: int64(0),
		Fn: func(src interface{}) (interface{}, error) {
			s, ok := src.(time.Duration)
			if !ok {
				return nil, errors.New("src type :time.Duration not matching")
			}
			if s == 0 {
				return nil, nil
			}
			return int64(s / d), nil
		},
	}
}

func strToTimeConverter() copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: copier.String,
		DstType: time.Time{},
		Fn: func(src interface{}) (interface{}, error) {
			s, ok := src.(string)
			if !ok {
				return nil, errors.New("src type :string not matching")
			}
			if s == "" {
				return nil, nil
			}
			return time.ParseInLocation(time.DateTime, s, time.Local)
		},
	}
}

func timeToStrConverter() copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: time.Time{},
		DstType: copier.String,
		Fn: func(src interface{}) (interface{}, error) {
			s, ok := src.(time.Time)
			if !ok {
				return nil, errors.New("src type :time.Time not matching")
			}
			if s.Equal(time.Time{}) {
				return "", nil
			}
			return s.Format(time.DateTime), nil
		},
	}
}

func twoDsliceToListValueConverter[E any]() copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: [][]E{},
		DstType: []*structpb.ListValue{},
		Fn: func(src interface{}) (interface{}, error) {
			srcList, ok := src.([][]E)
			if !ok {
				return nil, errors.New("src type :[][]E not matching")
			}
			dst := make([]*structpb.ListValue, len(srcList))
			var err error
			for i, v := range srcList {
				vinterfaces := make([]interface{}, len(v))
				for j, s := range v {
					vinterfaces[j] = s
				}
				dst[i], err = structpb.NewList(vinterfaces)
				if err != nil {
					return nil, err
				}
			}
			return dst, nil
		},
	}
}

func listValueTotwoDsliceConverter[E any]() copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: []*structpb.ListValue{},
		DstType: [][]E{},
		Fn: func(src interface{}) (interface{}, error) {
			srcList, ok := src.([]*structpb.ListValue)
			if !ok {
				return nil, errors.New("src type :[]*structpb.ListValue not matching")
			}
			dst := make([][]E, len(srcList))
			for i, v := range srcList {
				vs := v.AsSlice()
				dst[i] = make([]E, len(vs))
				for j, s := range vs {
					dst[i][j], ok = s.(E)
					if !ok {
						return nil, errors.New("dst type not matching")
					}
				}
			}
			return dst, nil
		},
	}
}

func mapToMapValueConverter() copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: map[string]interface{}{},
		DstType: map[string]*structpb.Value{},
		Fn: func(src interface{}) (interface{}, error) {
			srcMap, ok := src.(map[string]interface{})
			if !ok {
				return nil, errors.New("src type :map[string]interface{} not matching")
			}
			dst := make(map[string]*structpb.Value)
			var err error
			for k, v := range srcMap {
				dst[k], err = structpb.NewValue(v)
				if err != nil {
					return nil, err
				}
			}
			return dst, nil
		},
	}
}

func mapValueToMapConverter() copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: map[string]*structpb.Value{},
		DstType: map[string]interface{}{},
		Fn: func(src interface{}) (interface{}, error) {
			srcMap, ok := src.(map[string]*structpb.Value)
			if !ok {
				return nil, errors.New("src type :map[string]*structpb.Value not matching")
			}
			dst := make(map[string]interface{})
			for k, v := range srcMap {
				dst[k] = v.AsInterface()
			}
			return dst, nil
		},
	}
}

func structToMapValueConverter(typeStruct interface{}) copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: typeStruct,
		DstType: map[string]*structpb.Value{},
		Fn: func(src interface{}) (interface{}, error) {
			srcBytes, err := json.Marshal(src)
			if err != nil {
				return nil, err
			}
			middle := make(map[string]interface{})
			err = json.Unmarshal(srcBytes, &middle)
			if err != nil {
				return nil, err
			}
			dst := make(map[string]*structpb.Value)
			for k, v := range middle {
				dst[k], err = structpb.NewValue(v)
				if err != nil {
					return nil, err
				}
			}

			return dst, nil
		},
	}
}

func strToUUIDConverters() []copier.TypeConverter {
	return []copier.TypeConverter{
		{
			SrcType: copier.String,
			DstType: uuid.UUID{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(string)
				if !ok {
					return nil, errors.New("src type :string not matching")
				}
				return uuid.Parse(s)
			},
		},
		{
			SrcType: []string{},
			DstType: []uuid.UUID{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]string)
				if !ok {
					return nil, errors.New("src type :[]string not matching")
				}
				if s == nil {
					return nil, nil
				}
				var err error
				dst := make([]uuid.UUID, len(s))
				for i, v := range s {
					dst[i], err = uuid.Parse(v)
					if err != nil {
						return nil, err
					}
				}
				return dst, nil
			},
		},
	}
}

func wrappersToTypeConverters() []copier.TypeConverter {
	wrappersToPointerConverters := []copier.TypeConverter{
		{
			SrcType: &wrappers.DoubleValue{},
			DstType: new(float64),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.DoubleValue)
				if !ok {
					return nil, errors.New("src type :*wrappers.DoubleValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				return &s.Value, nil
			},
		},
		{
			SrcType: &wrappers.FloatValue{},
			DstType: new(float32),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.FloatValue)
				if !ok {
					return nil, errors.New("src type :*wrappers.FloatValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				return &s.Value, nil
			},
		},
		{
			SrcType: &wrappers.Int64Value{},
			DstType: new(int64),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.Int64Value)
				if !ok {
					return nil, errors.New("src type :*wrappers.Int64Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				return &s.Value, nil
			},
		},
		{
			SrcType: &wrappers.UInt64Value{},
			DstType: new(uint64),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.UInt64Value)
				if !ok {
					return nil, errors.New("src type :*wrappers.UInt64Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				return &s.Value, nil
			},
		},
		{
			SrcType: &wrappers.Int32Value{},
			DstType: new(int32),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.Int32Value)
				if !ok {
					return nil, errors.New("src type :*wrappers.Int32Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				return &s.Value, nil
			},
		},
		{
			SrcType: &wrappers.UInt32Value{},
			DstType: new(uint32),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.UInt32Value)
				if !ok {
					return nil, errors.New("src type :*wrappers.UInt32Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				return &s.Value, nil
			},
		},
		{
			SrcType: &wrappers.StringValue{},
			DstType: new(string),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.StringValue)
				if !ok {
					return nil, errors.New("src type :*wrappers.StringValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				return &s.Value, nil
			},
		},
		{
			SrcType: &wrappers.BoolValue{},
			DstType: new(bool),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.BoolValue)
				if !ok {
					return nil, errors.New("src type :*wrappers.BoolValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				return &s.Value, nil
			},
		},
		{
			SrcType: &wrappers.BytesValue{},
			DstType: new([]byte),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.BytesValue)
				if !ok {
					return nil, errors.New("src type :*wrappers.BytesValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				return &s.Value, nil
			},
		},
	}
	wrappersToSlicePointerConverters := []copier.TypeConverter{
		{
			SrcType: []*wrappers.DoubleValue{},
			DstType: []*float64{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.DoubleValue)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.DoubleValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				dst := make([]*float64, len(s))
				for i, v := range s {
					if v == nil {
						dst[i] = nil
					} else {
						dst[i] = &v.Value
					}
				}
				return dst, nil
			},
		},
		{
			SrcType: []*wrappers.FloatValue{},
			DstType: []*float32{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.FloatValue)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.FloatValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				dst := make([]*float32, len(s))
				for i, v := range s {
					if v == nil {
						dst[i] = nil
					} else {
						dst[i] = &v.Value
					}
				}
				return dst, nil
			},
		},
		{
			SrcType: []*wrappers.Int64Value{},
			DstType: []*int64{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.Int64Value)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.Int64Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				dst := make([]*int64, len(s))
				for i, v := range s {
					if v == nil {
						dst[i] = nil
					} else {
						dst[i] = &v.Value
					}
				}
				return dst, nil
			},
		},
		{
			SrcType: []*wrappers.UInt64Value{},
			DstType: []*uint64{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.UInt64Value)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.UInt64Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				dst := make([]*uint64, len(s))
				for i, v := range s {
					if v == nil {
						dst[i] = nil
					} else {
						dst[i] = &v.Value
					}
				}
				return dst, nil
			},
		},
		{
			SrcType: []*wrappers.Int32Value{},
			DstType: []*int32{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.Int32Value)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.Int32Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				dst := make([]*int32, len(s))
				for i, v := range s {
					if v == nil {
						dst[i] = nil
					} else {
						dst[i] = &v.Value
					}
				}
				return dst, nil
			},
		},
		{
			SrcType: []*wrappers.UInt32Value{},
			DstType: []*uint32{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.UInt32Value)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.UInt32Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				dst := make([]*uint32, len(s))
				for i, v := range s {
					if v == nil {
						dst[i] = nil
					} else {
						dst[i] = &v.Value
					}
				}
				return dst, nil
			},
		},
		{
			SrcType: []*wrappers.StringValue{},
			DstType: []*string{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.StringValue)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.StringValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				dst := make([]*string, len(s))
				for i, v := range s {
					if v == nil {
						dst[i] = nil
					} else {
						dst[i] = &v.Value
					}
				}
				return dst, nil
			},
		},
		{
			SrcType: []*wrappers.BoolValue{},
			DstType: []*bool{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.BoolValue)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.BoolValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				dst := make([]*bool, len(s))
				for i, v := range s {
					if v == nil {
						dst[i] = nil
					} else {
						dst[i] = &v.Value
					}
				}
				return dst, nil
			},
		},
		{
			SrcType: []*wrappers.BytesValue{},
			DstType: []*[]byte{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.BytesValue)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.BytesValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				dst := make([]*[]byte, len(s))
				for i, v := range s {
					if v == nil {
						dst[i] = nil
					} else {
						dst[i] = &v.Value
					}
				}
				return dst, nil
			},
		},
	}
	wrappersToValueConverters := []copier.TypeConverter{
		{
			SrcType: &wrappers.DoubleValue{},
			DstType: float64(0),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.DoubleValue)
				if !ok {
					return nil, errors.New("src type :*wrappers.DoubleValue not matching")
				}
				return s.GetValue(), nil
			},
		},
		{
			SrcType: &wrappers.FloatValue{},
			DstType: float32(0),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.FloatValue)
				if !ok {
					return nil, errors.New("src type :*wrappers.FloatValue not matching")
				}
				return s.GetValue(), nil
			},
		},
		{
			SrcType: &wrappers.Int64Value{},
			DstType: int64(0),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.Int64Value)
				if !ok {
					return nil, errors.New("src type :*wrappers.Int64Value not matching")
				}
				return s.GetValue(), nil
			},
		},
		{
			SrcType: &wrappers.UInt64Value{},
			DstType: uint64(0),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.UInt64Value)
				if !ok {
					return nil, errors.New("src type :*wrappers.UInt64Value not matching")
				}
				return s.GetValue(), nil
			},
		},
		{
			SrcType: &wrappers.Int32Value{},
			DstType: int32(0),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.Int32Value)
				if !ok {
					return nil, errors.New("src type :*wrappers.Int32Value not matching")
				}
				return s.GetValue(), nil
			},
		},
		{
			SrcType: &wrappers.UInt32Value{},
			DstType: uint32(0),
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.UInt32Value)
				if !ok {
					return nil, errors.New("src type :*wrappers.UInt32Value not matching")
				}
				return s.GetValue(), nil
			},
		},
		{
			SrcType: &wrappers.StringValue{},
			DstType: "",
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.StringValue)
				if !ok {
					return nil, errors.New("src type :*wrappers.StringValue not matching")
				}
				return s.GetValue(), nil
			},
		},
		{
			SrcType: &wrappers.BoolValue{},
			DstType: false,
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.BoolValue)
				if !ok {
					return nil, errors.New("src type :*wrappers.BoolValue not matching")
				}
				return s.GetValue(), nil
			},
		},
		{
			SrcType: &wrappers.BytesValue{},
			DstType: []byte{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.(*wrappers.BytesValue)
				if !ok {
					return nil, errors.New("src type :*wrappers.BytesValue not matching")
				}
				return s.GetValue(), nil
			},
		},
	}
	// 补全 wrappersToValueConverters 的 slice 版本
	wrappersToSliceValueConverters := []copier.TypeConverter{
		{
			SrcType: []*wrappers.DoubleValue{},
			DstType: []float64{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.DoubleValue)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.DoubleValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				return kit.MapFunc(s, func(v *wrappers.DoubleValue) float64 { return v.GetValue() }), nil
			},
		},
		{
			SrcType: []*wrappers.FloatValue{},
			DstType: []float32{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.FloatValue)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.FloatValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				return kit.MapFunc(s, func(v *wrappers.FloatValue) float32 { return v.GetValue() }), nil
			},
		},
		{
			SrcType: []*wrappers.Int64Value{},
			DstType: []int64{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.Int64Value)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.Int64Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				return kit.MapFunc(s, func(v *wrappers.Int64Value) int64 { return v.GetValue() }), nil
			},
		},
		{
			SrcType: []*wrappers.UInt64Value{},
			DstType: []uint64{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.UInt64Value)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.UInt64Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				return kit.MapFunc(s, func(v *wrappers.UInt64Value) uint64 { return v.GetValue() }), nil
			},
		},
		{
			SrcType: []*wrappers.Int32Value{},
			DstType: []int32{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.Int32Value)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.Int32Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				return kit.MapFunc(s, func(v *wrappers.Int32Value) int32 { return v.GetValue() }), nil
			},
		},
		{
			SrcType: []*wrappers.UInt32Value{},
			DstType: []uint32{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.UInt32Value)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.UInt32Value not matching")
				}
				if s == nil {
					return nil, nil
				}
				return kit.MapFunc(s, func(v *wrappers.UInt32Value) uint32 { return v.GetValue() }), nil
			},
		},
		{
			SrcType: []*wrappers.StringValue{},
			DstType: []string{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.StringValue)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.StringValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				return kit.MapFunc(s, func(v *wrappers.StringValue) string { return v.GetValue() }), nil
			},
		},
		{
			SrcType: []*wrappers.BoolValue{},
			DstType: []bool{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.BoolValue)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.BoolValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				return kit.MapFunc(s, func(v *wrappers.BoolValue) bool { return v.GetValue() }), nil
			},
		},
		{
			SrcType: []*wrappers.BytesValue{},
			DstType: [][]byte{},
			Fn: func(src interface{}) (interface{}, error) {
				s, ok := src.([]*wrappers.BytesValue)
				if !ok {
					return nil, errors.New("src type :[]*wrappers.BytesValue not matching")
				}
				if s == nil {
					return nil, nil
				}
				return kit.MapFunc(s, func(v *wrappers.BytesValue) []byte { return v.GetValue() }), nil
			},
		},
	}
	return slices.Concat(
		wrappersToPointerConverters,
		wrappersToSlicePointerConverters,
		wrappersToValueConverters,
		wrappersToSliceValueConverters,
	)
}

func pbStructToStructConverter[E any]() copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: &structpb.Struct{},
		DstType: new(E),
		Fn: func(src interface{}) (interface{}, error) {
			srcMap := src.(*structpb.Struct).AsMap()
			jsonBytes, err := json.Marshal(srcMap)
			if err != nil {
				return nil, err
			}
			var dst E
			err = json.Unmarshal(jsonBytes, &dst)
			if err != nil {
				return nil, err
			}
			return &dst, nil
		},
	}
}

func structToPbStructConverter[E any]() copier.TypeConverter {
	return copier.TypeConverter{
		SrcType: new(E),
		DstType: &structpb.Struct{},
		Fn: func(src interface{}) (interface{}, error) {
			srcBytes, err := json.Marshal(src)
			if err != nil {
				return nil, err
			}
			var dst = &structpb.Struct{}
			err = json.Unmarshal(srcBytes, &dst)
			if err != nil {
				return nil, err
			}
			return dst, nil
		},
	}
}
