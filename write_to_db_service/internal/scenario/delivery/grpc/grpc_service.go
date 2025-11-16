package grpc

import (
	"context"

	"github.com/Maksim646/load_test/pkg/logger"
	"github.com/Maksim646/load_test/pkg/tracing"
	"github.com/Maksim646/load_test/write_to_db_service/config"
	"github.com/Maksim646/load_test/write_to_db_service/internal/scenario/commands"
	"github.com/Maksim646/load_test/write_to_db_service/internal/scenario/service"
	writerToDbService "github.com/Maksim646/load_test/write_to_db_service/proto/write_to_db_reader"
	"github.com/go-playground/validator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type grpcService struct {
	log logger.Logger
	cfg *config.Config
	v   *validator.Validate
	ws  *service.WriteToDbService
}

func NewWriterToDbGrpcService(log logger.Logger, cfg *config.Config, v *validator.Validate, ws *service.WriteToDbService) *grpcService {
	return &grpcService{log: log, cfg: cfg, v: v, ws: ws}
}

func (s *grpcService) SaveRequest(ctx context.Context, req *writerToDbService.SaveRequestReq) (*emptypb.Empty, error) {

	ctx, span := tracing.StartGrpcServerTracerSpan(ctx, "grpcService.SaveRequest")
	defer span.Finish()

	command := commands.NewWriteToDbCommand(
		req.SessionID,
		req.Url,
		req.Headers,
		req.Method,
		[]byte(req.Body),
		req.Timestamp.AsTime().Unix(),
	)
	if err := s.v.StructCtx(ctx, command); err != nil {
		s.log.WarnMsg("validate", err)
		return nil, s.errResponse(codes.InvalidArgument, err)
	}

	err := s.ws.Commands.WriteToDb.Handle(ctx, command)
	if err != nil {
		s.log.WarnMsg("CreateProduct.Handle", err)
		return nil, s.errResponse(codes.Internal, err)
	}

	return &emptypb.Empty{}, nil
}

func (s *grpcService) errResponse(c codes.Code, err error) error {
	return status.Error(c, err.Error())
}
