package handlers

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Oleg2210/gophkeeper/internal/models"
	"github.com/Oleg2210/gophkeeper/internal/server/service"
	pb "github.com/Oleg2210/gophkeeper/proto"
)

// Handler реализует gRPC-сервер GophKeeper.
// Отвечает за обработку входящих запросов, валидацию и вызов бизнес-логики.
type Handler struct {
	pb.UnimplementedGophKeeperServer
	svc        *service.Service
	jwtService *JWTService
}

// New создаёт новый Handler с переданными зависимостями.
func New(svc *service.Service, jwtService *JWTService) *Handler {
	return &Handler{svc: svc, jwtService: jwtService}
}

// Register регистрирует нового пользователя.
// Валидирует входные данные, вызывает сервис регистрации и возвращает JWT-токен.
func (h *Handler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	if req.Login == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "login and password are required")
	}

	user, err := h.svc.Register(ctx, req.Login, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrUserAlreadyExists) {
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		}
		return nil, status.Error(codes.Internal, "failed to register")
	}

	token, err := h.jwtService.Generate(user.ID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &pb.RegisterResponse{Token: token}, nil
}

// Login выполняет аутентификацию пользователя.
// При успешной проверке логина и пароля возвращает JWT-токен.
func (h *Handler) Login(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	if req.Login == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "login and password are required")
	}

	user, err := h.svc.Authenticate(ctx, req.Login, req.Password)
	if err != nil {
		switch err {
		case service.ErrUserNotFound:
			return nil, status.Error(codes.NotFound, "user not found")
		case service.ErrInvalidPassword:
			return nil, status.Error(codes.Unauthenticated, "invalid password")
		default:
			return nil, status.Error(codes.Internal, "failed to login")
		}
	}

	token, err := h.jwtService.Generate(user.ID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &pb.RegisterResponse{Token: token}, nil
}

// AddSecret создаёт новый секрет пользователя.
func (h *Handler) AddSecret(ctx context.Context, req *pb.AddSecretRequest) (*pb.AddSecretResponse, error) {
	userID, err := h.validateToken(req.Token)
	if err != nil {
		return nil, err
	}

	if req.Name == "" || req.Type == "" {
		return nil, status.Error(codes.InvalidArgument, "name and type are required")
	}

	secret, err := h.svc.AddSecret(ctx, userID, &models.Secret{
		Name:    req.Name,
		Type:    models.SecretType(req.Type),
		Payload: req.Payload,
		Meta:    req.Meta,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to add secret")
	}

	return &pb.AddSecretResponse{Id: secret.ID}, nil
}

// GetSecrets возвращает список всех секретов пользователя.
func (h *Handler) GetSecrets(ctx context.Context, req *pb.GetSecretsRequest) (*pb.GetSecretsResponse, error) {
	userID, err := h.validateToken(req.Token)
	if err != nil {
		return nil, err
	}

	secrets, err := h.svc.GetSecrets(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get secrets")
	}

	pbSecrets := make([]*pb.Secret, 0, len(secrets))
	for _, s := range secrets {
		pbSecrets = append(pbSecrets, modelToProto(s))
	}

	return &pb.GetSecretsResponse{Secrets: pbSecrets}, nil
}

// validateToken проверяет JWT-токен и возвращает userID.
// Возвращает ошибку, если токен отсутствует или невалиден.
func (h *Handler) validateToken(token string) (string, error) {
	if token == "" {
		return "", status.Error(codes.Unauthenticated, "token is required")
	}

	userID, err := h.jwtService.Validate(token)
	if err != nil {
		return "", status.Error(codes.Unauthenticated, "invalid token")
	}

	return userID, nil
}

// modelToProto преобразует модель Secret в protobuf-структуру.
func modelToProto(s *models.Secret) *pb.Secret {
	return &pb.Secret{
		Id:        s.ID,
		Name:      s.Name,
		Type:      string(s.Type),
		Payload:   s.Payload,
		Meta:      s.Meta,
		UpdatedAt: s.UpdatedAt.Unix(),
	}
}
