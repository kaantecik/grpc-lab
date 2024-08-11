package user

import (
	"context"

	"github.com/kaantecik/grpc-lab/internal/entity"
	userspb "github.com/kaantecik/grpc-lab/pkg/proto/user"
	"github.com/oklog/ulid/v2"
	"github.com/pkg/errors"
)

type (
	Handler struct {
		userspb.UnimplementedUserServiceServer

		repository *Repository
	}
)

func NewHandler(repository *Repository) *Handler {
	return &Handler{
		repository: repository,
	}
}

func (h *Handler) ListUsers(ctx context.Context, request *userspb.ListUsersRequest) (*userspb.ListUsersResponse, error) {
	users, err := h.repository.List(ctx, int(request.Page), int(request.PerPage))
	if err != nil {
		return nil, errors.Wrap(err, "faıled to list users")
	}

	response := &userspb.ListUsersResponse{
		Users: make([]*userspb.User, 0, len(users)),
	}

	for _, user := range users {
		response.Users = append(response.Users, &userspb.User{
			Id:         user.ID.String(),
			FirstName:  user.FirstName,
			LastName:   user.LastName,
			Email:      user.Email,
			IsVerified: user.IsVerified,
		})
	}

	return response, nil
}

func (h *Handler) CreateUser(ctx context.Context, request *userspb.CreateUserRequest) (*userspb.User, error) {
	user, err := h.repository.Create(ctx, &entity.User{
		ID:        ulid.Make(),
		FirstName: request.FirstName,
		LastName:  request.LastName,
		Email:     request.Email,
		Password:  request.Password,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to create user")
	}

	return &userspb.User{
		Id:         user.ID.String(),
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		Email:      user.Email,
		IsVerified: user.IsVerified,
	}, nil
}
