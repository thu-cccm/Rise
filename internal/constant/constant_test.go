package constant

import (
	"fmt"
	"testing"
)

func TestPodNameToTaskType(t *testing.T) {
	// Test case 1: Pod name without suffix after UUID
	podName1 := "tk-0-0b7a5d25-d27f-4a44-9562-d576b90f17db"
	taskType1, uuid1 := PodNameToTaskType(podName1)
	fmt.Printf("Test 1 - PodName: %s, TaskType: %s, UUID: %s\n", podName1, taskType1, uuid1)

	// Test case 2: Pod name with suffix after UUID
	podName2 := "tk-0-0b7a5d25-d27f-4a44-9562-d576b90f17db-0"
	taskType2, uuid2 := PodNameToTaskType(podName2)
	fmt.Printf("Test 2 - PodName: %s, TaskType: %s, UUID: %s\n", podName2, taskType2, uuid2)
}
