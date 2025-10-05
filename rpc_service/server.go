package main

import (
	"context"
	"log"
	"net"
	"ticket-scoring-service/domain/config"
	"ticket-scoring-service/domain/db"
	"ticket-scoring-service/rpc_service/endpoints"

	pb "ticket-scoring-service/rpc_service/proto"

	"gorm.io/gorm"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	pb.UnimplementedRatingServiceServer
	db *gorm.DB
}

func (s *server) AggregatedScoresOverPeriod(ctx context.Context, req *pb.PeriodRequest) (*pb.AggregatedScoresOverPeriodResponse, error) {
	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()
	result := endpoints.AggregatedScoresOverPeriod(s.db, startDate, endDate)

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

func (s *server) OverallQualityScore(ctx context.Context, req *pb.PeriodRequest) (*pb.OverallQualityScoreResponse, error) {
	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()
	score := endpoints.OverallQualityScore(s.db, startDate, endDate)
	return &pb.OverallQualityScoreResponse{Score: score}, nil
}

func (s *server) PeriodOverPeriodScoreChange(ctx context.Context, req *pb.PeriodRequest) (*pb.PeriodOverPeriodScoreChangeResponse, error) {
	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()
	scoreChange := endpoints.PeriodOverPeriodScoreChange(s.db, startDate, endDate)
	return &pb.PeriodOverPeriodScoreChangeResponse{ScoreChange: scoreChange}, nil
}

func (s *server) ScoresByTicket(ctx context.Context, req *pb.PeriodRequest) (*pb.ScoresByTicketResponse, error) {
	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()
	scores := endpoints.ScoresByTicket(s.db, startDate, endDate)

	response := make(map[int32]*pb.TicketScores)
	for key, value := range scores {
		response[int32(key)] = &pb.TicketScores{CategoryScores: value}
	}

	return &pb.ScoresByTicketResponse{Scores: response}, nil
}

func StartGRPCServer() {
	cfg := config.LoadConfig()

	database, err := db.OpenConnection(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	lis, err := net.Listen("tcp", ":"+cfg.ServiceGRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterRatingServiceServer(s, &server{db: database})
	reflection.Register(s)

	log.Printf("gRPC server is running on port %s", cfg.ServiceGRPCPort)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
