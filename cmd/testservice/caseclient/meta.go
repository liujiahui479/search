package caseclient

import "context"

type CaseClient interface {
	RunTestCase(ctx context.Context, servicePort, caseID, request string) (string, error)
}
