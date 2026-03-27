package internal

import "LogSolver/internal/service"

func Build(log string, aiResp service.AIResponse) service.Analysis {
	return service.Analysis{
		Message: log,
		Cause:   aiResp.Cause,
		Fix:     aiResp.Fix,
	}
}
