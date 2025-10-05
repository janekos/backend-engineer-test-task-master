package validation

import (
	pb "ticket-scoring-service/rpc_service/proto"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestPeriodRequest(t *testing.T) {
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	tomorrow := now.AddDate(0, 0, 1)
	oneWeekAgo := now.AddDate(0, 0, -7)
	elevenYearsAgo := now.AddDate(-11, 0, 0)

	tests := []struct {
		name        string
		req         *pb.PeriodRequest
		expectError bool
		errorCode   codes.Code
		description string
	}{
		{
			name:        "nil request",
			req:         nil,
			expectError: true,
			errorCode:   codes.InvalidArgument,
			description: "should reject nil request",
		},
		{
			name:        "nil start date",
			req:         &pb.PeriodRequest{StartDate: nil, EndDate: timestamppb.New(now)},
			expectError: true,
			errorCode:   codes.InvalidArgument,
			description: "should reject nil start date",
		},
		{
			name:        "nil end date",
			req:         &pb.PeriodRequest{StartDate: timestamppb.New(now), EndDate: nil},
			expectError: true,
			errorCode:   codes.InvalidArgument,
			description: "should reject nil end date",
		},
		{
			name:        "start after end",
			req:         &pb.PeriodRequest{StartDate: timestamppb.New(now), EndDate: timestamppb.New(yesterday)},
			expectError: true,
			errorCode:   codes.InvalidArgument,
			description: "should reject start date after end date",
		},
		{
			name:        "start in future",
			req:         &pb.PeriodRequest{StartDate: timestamppb.New(tomorrow), EndDate: timestamppb.New(tomorrow.AddDate(0, 0, 1))},
			expectError: true,
			errorCode:   codes.InvalidArgument,
			description: "should reject future start date",
		},
		{
			name:        "date range too large",
			req:         &pb.PeriodRequest{StartDate: timestamppb.New(elevenYearsAgo), EndDate: timestamppb.New(now)},
			expectError: true,
			errorCode:   codes.InvalidArgument,
			description: "should reject date range larger than 10 years",
		},
		{
			name:        "valid request",
			req:         &pb.PeriodRequest{StartDate: timestamppb.New(oneWeekAgo), EndDate: timestamppb.New(yesterday)},
			expectError: false,
			description: "should accept valid date range",
		},
		{
			name:        "same day request",
			req:         &pb.PeriodRequest{StartDate: timestamppb.New(yesterday), EndDate: timestamppb.New(yesterday)},
			expectError: false,
			description: "should accept same start and end date",
		},
		{
			name:        "safe range under 10 years",
			req:         &pb.PeriodRequest{StartDate: timestamppb.New(now.AddDate(-9, 0, 0)), EndDate: timestamppb.New(now)},
			expectError: false,
			description: "should accept safe range under 10 years",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end, err := PeriodRequest(tt.req)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none for %s", tt.description)
					return
				}

				if st, ok := status.FromError(err); ok {
					if st.Code() != tt.errorCode {
						t.Errorf("Expected error code %v but got %v for %s", tt.errorCode, st.Code(), tt.description)
					}
				} else {
					t.Errorf("Expected gRPC status error but got %T for %s", err, tt.description)
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got %v for %s", err, tt.description)
					return
				}

				// Validate returned values for successful cases
				expectedStart := tt.req.StartDate.AsTime()
				expectedEnd := tt.req.EndDate.AsTime()

				if !start.Equal(expectedStart) {
					t.Errorf("Expected start time %v but got %v", expectedStart, start)
				}

				if !end.Equal(expectedEnd) {
					t.Errorf("Expected end time %v but got %v", expectedEnd, end)
				}
			}
		})
	}
}

func TestPeriodRequestEdgeCases(t *testing.T) {
	now := time.Now()
	
	t.Run("boundary: safe range under maximum", func(t *testing.T) {
		// 9 years should definitely pass
		safeStart := now.AddDate(-9, 0, 0)
		req := &pb.PeriodRequest{
			StartDate: timestamppb.New(safeStart),
			EndDate:   timestamppb.New(now),
		}
		
		_, _, err := PeriodRequest(req)
		if err != nil {
			t.Errorf("Expected no error for 9 year range, got: %v", err)
		}
	})
	
	t.Run("boundary: clearly over maximum duration", func(t *testing.T) {
		// 11 years should definitely fail
		overMaxStart := now.AddDate(-11, 0, 0)
		req := &pb.PeriodRequest{
			StartDate: timestamppb.New(overMaxStart),
			EndDate:   timestamppb.New(now),
		}
		
		_, _, err := PeriodRequest(req)
		if err == nil {
			t.Error("Expected error for date range over 10 years")
		}
	})
}