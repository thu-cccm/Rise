package biz

func minRAMForModel(modelParams int64, precision string) int64 {
	var bytesPerParam int64
	switch precision {
	case "float32":
		bytesPerParam = 4
	case "float16", "bfloat16":
		bytesPerParam = 2
	case "float8", "int8", "int4":
		bytesPerParam = 1
	default:
		bytesPerParam = 2
	}
	weightsBytes := modelParams * bytesPerParam
	totalBytes := int64(float64(weightsBytes))
	const bytesPerMB = 1024 * 1024
	ramMB := totalBytes / bytesPerMB

	kvCacheMB := int64(float64(ramMB) * 0.2)
	frameworkOverheadMB := int64(2 * 1024) // 2GB = 2048MB
	totalMB := ramMB + kvCacheMB + frameworkOverheadMB
	totalMB = int64(float64(totalMB) * 1.2)
	// Round up to the nearest integer.
	if float64(totalMB) < float64(totalMB)*1.2 {
		totalMB++
	}
	return totalMB
}
