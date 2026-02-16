package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"

	"alerting_service/internal/alert"
	pb "alerting_service/pb"
)

type grpcServer struct {
	svc *alert.Service
	pb.UnimplementedAlertingServer
}

func (g *grpcServer) TriggerAlert(ctx context.Context, req *pb.TriggerRequest) (*pb.TriggerResponse, error) {
	a, err := g.svc.TriggerAlert(req.RuleId, req.Message)
	if err != nil {
		return nil, err
	}
	return &pb.TriggerResponse{Alert: &pb.Alert{Id: a.ID, RuleId: a.RuleID, Message: a.Message, Status: a.Status, Ts: a.TS}}, nil
}

func (g *grpcServer) ListAlerts(ctx context.Context, req *pb.ListAlertsRequest) (*pb.ListAlertsResponse, error) {
	list, _ := g.svc.ListAlerts()
	out := &pb.ListAlertsResponse{Alerts: make([]*pb.Alert, 0, len(list))}
	for _, a := range list {
		out.Alerts = append(out.Alerts, &pb.Alert{Id: a.ID, RuleId: a.RuleID, Message: a.Message, Status: a.Status, Ts: a.TS})
	}
	return out, nil
}

func (g *grpcServer) AcknowledgeAlert(ctx context.Context, req *pb.AcknowledgeRequest) (*pb.AcknowledgeResponse, error) {
	a, err := g.svc.AcknowledgeAlert(req.AlertId)
	if err != nil {
		return nil, err
	}
	return &pb.AcknowledgeResponse{Alert: &pb.Alert{Id: a.ID, RuleId: a.RuleID, Message: a.Message, Status: a.Status, Ts: a.TS}}, nil
}

// startGRPCServer starts the real gRPC server. This file is built only with -tags=with_grpc
func startGRPCServer(addr string, svc *alert.Service) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterAlertingServer(s, &grpcServer{svc: svc})
	log.Printf("gRPC server listening on %s\n", addr)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("gRPC server error: %v", err)
	}
}
