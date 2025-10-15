package kit

import (
	"fmt"
	"sort"
	"time"

	"github.com/robfig/cron/v3"
)

type CronItem struct {
	StartCron string
	EndCron   string
}

// interval 表示一段时间区间
type interval struct {
	start time.Time
	end   time.Time
	id    int
}

// DetectCronConflicts 检测未来一周的 Cron 区间冲突
func DetectCronConflicts(items []CronItem) ([]int, error) {
	var intervals []interval

	now := time.Now()
	endTime := now.Add(7 * 24 * time.Hour) // 未来一周

	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)

	for id, item := range items {
		onSchedule, err := parser.Parse(item.StartCron)
		if err != nil {
			return nil, fmt.Errorf("invalid StartCron for item %d: %v", id, err)
		}
		offSchedule, err := parser.Parse(item.EndCron)
		if err != nil {
			return nil, fmt.Errorf("invalid EndCron for item %d: %v", id, err)
		}

		onTime := onSchedule.Next(now)
		offTime := offSchedule.Next(now)

		// 生成未来一周内所有区间
		for onTime.Before(endTime) {
			// 如果 offTime 在 onTime 前面，说明跨天，增加一天或多天直到覆盖 onTime
			for !offTime.After(onTime) {
				offTime = offSchedule.Next(offTime)
			}

			intervals = append(intervals, interval{start: onTime, end: offTime, id: id})

			// 移动到下一个 onTime
			onTime = onSchedule.Next(onTime)
			offTime = offSchedule.Next(offTime)
		}
	}

	// 按 start 排序
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i].start.Before(intervals[j].start)
	})

	conflictIDs := make(map[int]struct{})

	// 检测区间重叠
	for i := 0; i < len(intervals)-1; i++ {
		for j := i + 1; j < len(intervals); j++ {
			if intervals[j].start.Before(intervals[i].end) { // 有冲突
				conflictIDs[intervals[i].id] = struct{}{}
				conflictIDs[intervals[j].id] = struct{}{}
			} else {
				break // 已排序，后面不会再冲突
			}
		}
	}

	var result []int
	for id := range conflictIDs {
		result = append(result, id)
	}
	return result, nil
}
