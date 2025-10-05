package validation

import (
	pb "ticket-scoring-service/rpc_service/proto"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func PeriodRequest(req *pb.PeriodRequest) (start, end time.Time, err error) {
	if req == nil || req.StartDate == nil || req.EndDate == nil {
		return time.Time{}, time.Time{}, status.Error(codes.InvalidArgument, "start_date and end_date are required")
	}
	start, end = req.StartDate.AsTime(), req.EndDate.AsTime()
	if start.After(end) {
		return time.Time{}, time.Time{}, status.Error(codes.InvalidArgument, "start_date must be before end_date")
	}
	if start.After(time.Now()) {
		return time.Time{}, time.Time{}, status.Error(codes.InvalidArgument, "start_date cannot be in the future")
	}
	if end.Sub(start) > 10*365*24*time.Hour {
		return time.Time{}, time.Time{}, status.Error(codes.InvalidArgument, "date range too large (maximum 10 years)")
	}
	return start, end, nil
}
