package domain

import "fmt"

type Problem struct {
	Code           string
	Message        string
	CurrentVersion uint64
	Details        any
}

func FailDetails(code, message string, details any) error {
	return &Problem{Code: code, Message: message, Details: details}
}

func (p *Problem) Error() string { return p.Message }
func Fail(code, format string, args ...any) error {
	return &Problem{Code: code, Message: fmt.Sprintf(format, args...)}
}
func VersionProblem(current uint64) error {
	return &Problem{Code: "version_conflict", Message: "case_version 与当前版本不一致", CurrentVersion: current}
}
