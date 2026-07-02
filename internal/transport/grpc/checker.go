package grpc

import (
	"context"

	riskcfgv1 "github.com/Mimist-Illusionard/riskcfg/api/grpc/v1"
	"github.com/Mimist-Illusionard/riskcfg/internal/parser"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrParseTree = status.Errorf(codes.InvalidArgument, "check: tree parse failed")

type RuleChecker struct {
	riskcfgv1.UnimplementedRuleCheckerServiceServer

	r *rules.Registry
}

func NewRuleChecker(r *rules.Registry) *RuleChecker {
	return &RuleChecker{r: r}
}

func (rc *RuleChecker) Check(ctx context.Context, request *riskcfgv1.CheckRequest) (*riskcfgv1.CheckResponse, error) {
	tree, err := parser.ParseBytes(ctx, request.File)
	if err != nil {
		return nil, ErrParseTree
	}

	res := problem.ConvertToArray(rc.r.Check(ctx, tree))
	return &riskcfgv1.CheckResponse{Problems: res}, nil
}
