package checker

import (
	"fmt"
	"net/http"
	"time"
)

type CheckResult struct {
	Target string
	Status string
	Err  error
}

func CheckURL(url string) CheckResult{
	client:=http.Client{
		Timeout: 5 * time.Second,
	}
	resp, err:=client.Get(url)
	if err!=nil {
	     return CheckResult{Target: url, Err: fmt.Errorf("failed to reach the URL: %v", err)}
	}
	defer resp.Body.Close()
	return CheckResult{Target: url, Status: resp.Status}
}