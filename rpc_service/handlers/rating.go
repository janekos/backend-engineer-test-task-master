package handlers

import (
	"context"
	"fmt"

	"ticket-scoring-service/rpc_service/endpoints"
	pb "ticket-scoring-service/rpc_service/proto"
	"ticket-scoring-service/rpc_service/validation"

	"gorm.io/gorm"
)

type RatingHandler struct {
	pb.UnimplementedRatingServiceServer
	db *gorm.DB
}

func NewRatingHandler(db *gorm.DB) *RatingHandler {
	return &RatingHandler{db: db}
}

func (h *RatingHandler) AggregatedScoresOverPeriod(ctx context.Context, req *pb.PeriodRequest) (*pb.AggregatedScoresOverPeriodResponse, error) {
	start, end, err := validation.PeriodRequest(req)
	if err != nil {
		return nil, err
	}

	result, err := endpoints.AggregatedScoresOverPeriod(ctx, h.db, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get aggregated scores: %w", err)
	}

	response := make(map[string]*pb.AggregateCategoryResult)
	for key, value := range result {
		datePercentages := make(map[string]float64)
		for date, percentage := range value.DatePercentages {
			datePercentages[date.Format("2006-01-02")] = percentage
		}
		response[key] = &pb.AggregateCategoryResult{
			Ratings:         int32(value.Ratings),
			DatePercentages: datePercentages,
			Score:           value.Score,
		}
	}
	return &pb.AggregatedScoresOverPeriodResponse{Result: response}, nil
}

func (h *RatingHandler) OverallQualityScore(ctx context.Context, req *pb.PeriodRequest) (*pb.OverallQualityScoreResponse, error) {
	start, end, err := validation.PeriodRequest(req)
	if err != nil {
		return nil, err
	}
	score, err := endpoints.OverallQualityScore(ctx, h.db, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get overall quality score: %w", err)
	}
	return &pb.OverallQualityScoreResponse{Score: score}, nil
}

func (h *RatingHandler) PeriodOverPeriodScoreChange(ctx context.Context, req *pb.PeriodRequest) (*pb.PeriodOverPeriodScoreChangeResponse, error) {
	start, end, err := validation.PeriodRequest(req)
	if err != nil {
		return nil, err
	}
	scoreChange, err := endpoints.PeriodOverPeriodScoreChange(ctx, h.db, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get period over period score change: %w", err)
	}
	return &pb.PeriodOverPeriodScoreChangeResponse{ScoreChange: scoreChange}, nil
}

func (h *RatingHandler) ScoresByTicket(ctx context.Context, req *pb.PeriodRequest) (*pb.ScoresByTicketResponse, error) {
	start, end, err := validation.PeriodRequest(req)
	if err != nil {
		return nil, err
	}
	scores, err := endpoints.ScoresByTicket(ctx, h.db, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get scores by ticket: %w", err)
	}
	response := make(map[int32]*pb.TicketScores)
	for key, value := range scores {
		response[int32(key)] = &pb.TicketScores{CategoryScores: value}
	}
	return &pb.ScoresByTicketResponse{Scores: response}, nil
}
