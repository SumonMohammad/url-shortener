package server

import (
	"context"
	"urlshortener/internal/shortener/service"
	pb "urlshortener/pkg/grpc"
)

type ShortenerServer struct {
	pb.UnimplementedShortenerServiceServer
	service service.ShortenerService
}

func NewShortenerServer(s service.ShortenerService) *ShortenerServer {
	return &ShortenerServer{service: s}
}

func (s *ShortenerServer) Shorten(ctx context.Context, req *pb.ShortenRequest) (*pb.ShortenResponse, error) {
	shortCode, err := s.service.ShortenURL(req.LongUrl)
	if err != nil {
		return nil, err
	}

	return &pb.ShortenResponse{
		ShortUrl: shortCode,
	}, nil
}

func (s *ShortenerServer) Resolve(ctx context.Context, req *pb.ResolveRequest) (*pb.ResolveResponse, error) {
	originalURL, err := s.service.ResolveURL(req.Code)
	if err != nil {
		return nil, err
	}

	return &pb.ResolveResponse{
		LongUrl: originalURL,
	}, nil
}
