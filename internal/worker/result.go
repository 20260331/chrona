package worker

func success(result map[string]any) Outcome {
	return Outcome{Classification: "success", Result: result}
}
