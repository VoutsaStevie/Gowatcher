package checker

import (
	"net/http"
	"time"
	"errors"
	"fmt"
	"gowatcher/internal/config"
)

type CheckResult struct {
	InputTarget config.InputTarget
	Status string
	Err  error
}

type ReportEntry struct{
	Name string
	URL string
	Owner string
	Status string // "inaccessible"
	ErrMsg string // Message d'erreur
}

func CheckURL(target config.InputTarget) CheckResult{
	client:=http.Client{
		Timeout: 5 * time.Second,
	}
	resp, err:=client.Get(target.URL)
	if err!=nil {
	     return CheckResult{InputTarget: target, Err: &UnreachableError{URL: target.URL, Err: err,},}
	}
	defer resp.Body.Close()
	return CheckResult{InputTarget: target, Status: resp.Status}
}

func ConvertToReportEntry(res CheckResult) ReportEntry{
	report := ReportEntry{
		Name:res.InputTarget.Name,
		URL: res.InputTarget.URL,
		Owner: res.InputTarget.Owner,
		Status: res.Status,
	}
	if res.Err !=nil{
		var unreachable *UnreachableError
		if errors.As(res.Err, &unreachable){
			report.Status = "unreachable"
			report.ErrMsg = fmt.Sprintf("URL unreachable: %v", unreachable.URL)
		}else{
			report.Status = "error"
			report.ErrMsg = fmt.Sprintf("generic Error: %v", res.Err)
		}
	}
	return report
}