package service

import (
	"context"

	pb "github.com/infinitas-plus/zw-go-kit/test/internal/app1/api"
)

type GeoAddressService struct {
	pb.UnimplementedGeoAddressServer
}

func NewGeoAddressService() (*GeoAddressService, pb.GeoAddressServer, pb.GeoAddressHTTPServer) {
	s := &GeoAddressService{}
	return s, s, s
}
func (s *GeoAddressService) SearchAddress(ctx context.Context, req *pb.SearchAddressRequest) (*pb.MapAddressReply, error) {
	return &pb.MapAddressReply{}, nil
}
