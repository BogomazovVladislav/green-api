package grpc

import (
	"context"
	"log/slog"

	"google.golang.org/protobuf/encoding/protojson"
	"whatsapp-go/internal/domain/send"
	"whatsapp-go/internal/domain/sendFile"
	"whatsapp-go/internal/infrastructure/http/greenapi"
	pb "whatsapp-go/proto"
)

type Server struct {
	pb.UnimplementedWhatsAppServiceServer
	client *greenapi.Client
	log    *slog.Logger
}

func NewServer(client *greenapi.Client, log *slog.Logger) *Server {
	return &Server{
		client: client,
		log:    log,
	}
}

var protoUnmarshaler = protojson.UnmarshalOptions{
	DiscardUnknown: true,
}

func (s *Server) GetSettings(ctx context.Context, req *pb.InstanceRequest) (*pb.GetSettingsResponse, error) {
	s.log.Debug("gRPC GetSettings", "idInstance", req.IdInstance)

	body, err := s.client.Get(ctx, req.IdInstance, req.ApiTokenInstance, "getSettings")
	if err != nil {
		return nil, err
	}

	var resp pb.GetSettingsResponse
	if err := protoUnmarshaler.Unmarshal(body, &resp); err != nil {
		s.log.Error("failed to unmarshal GetSettings", "error", err)
		return nil, err
	}
	return &resp, nil
}

func (s *Server) GetStateInstance(ctx context.Context, req *pb.InstanceRequest) (*pb.GetStateInstanceResponse, error) {
	body, err := s.client.Get(ctx, req.IdInstance, req.ApiTokenInstance, "getStateInstance")
	if err != nil {
		return nil, err
	}

	var resp pb.GetStateInstanceResponse
	if err := protoUnmarshaler.Unmarshal(body, &resp); err != nil {
		s.log.Error("failed to unmarshal GetStateInstance", "error", err)
		return nil, err
	}
	return &resp, nil
}

func (s *Server) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
	msg := send.NewMessage(req.Phone, req.Message)

	body, err := s.client.Post(ctx, req.IdInstance, req.ApiTokenInstance, "sendMessage", msg.FormatPayload())
	if err != nil {
		return nil, err
	}

	var resp pb.SendMessageResponse
	if err := protoUnmarshaler.Unmarshal(body, &resp); err != nil {
		s.log.Error("failed to unmarshal SendMessage", "error", err)
		return nil, err
	}
	return &resp, nil
}

func (s *Server) SendFileByUrl(ctx context.Context, req *pb.SendFileByUrlRequest) (*pb.SendFileByUrlResponse, error) {
	file := sendFile.NewFile(req.Phone, req.UrlFile, req.FileName)

	body, err := s.client.Post(ctx, req.IdInstance, req.ApiTokenInstance, "sendFileByUrl", file.FormatPayload())
	if err != nil {
		return nil, err
	}

	var resp pb.SendFileByUrlResponse
	if err := protoUnmarshaler.Unmarshal(body, &resp); err != nil {
		s.log.Error("failed to unmarshal SendFileByUrl", "error", err)
		return nil, err
	}
	return &resp, nil
}
