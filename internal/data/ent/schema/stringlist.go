package schema

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

// 自定义类型
type StringList []string

// 写入数据库时调用
func (s StringList) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "", nil
	}
	return strings.Join(s, ","), nil
}

// 从数据库读出时调用
func (s *StringList) Scan(value interface{}) error {
	if value == nil {
		*s = []string{}
		return nil
	}

	switch v := value.(type) {
	case string:
		if v == "" {
			*s = []string{}
		} else {
			*s = strings.Split(v, ",")
		}
		return nil
	case []byte: // 有些 driver 返回 []byte
		str := string(v)
		if str == "" {
			*s = []string{}
		} else {
			*s = strings.Split(str, ",")
		}
		return nil
	default:
		return fmt.Errorf("unsupported type %T", v)
	}
}
