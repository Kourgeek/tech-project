package handler

import (
	"context"
	"time"

	"user-service/internal/model"
	"user-service/internal/user/service"
	"user-service/internal/address/service"
	"user-service/internal/wishlist/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pb "projects/user-service/proto/gen/user/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserServiceServer struct {
	pb.UnimplementedUserServiceServer
	userService    *service.UserService
	addressService *service.AddressService
	wishlistService *service.WishlistService
}

func NewUserServiceServer(
	userService *service.UserService,
	addressService *service.AddressService,
	wishlistService *service.WishlistService,
) *UserServiceServer {
	return &UserServiceServer{
		userService:     userService,
		addressService:  addressService,
		wishlistService: wishlistService,
	}
}

func (s *UserServiceServer) toProtoUser(user *model.User) *pb.User {
	return &pb.User{
		Id:         user.ID.String(),
		Email:      user.Email,
		Phone:      user.Phone,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		AvatarUrl:  user.AvatarURL,
		Role:       user.Role,
		CreatedAt:  timestamppb.New(user.CreatedAt),
		UpdatedAt:  timestamppb.New(user.UpdatedAt),
	}
}

func (s *UserServiceServer) toProtoAddress(addr *model.Address) *pb.Address {
	return &pb.Address{
		Id:         addr.ID.String(),
		UserId:     addr.UserID.String(),
		Type:       addr.Type,
		FullName:   addr.FullName,
		Line1:      addr.Line1,
		Line2:      addr.Line2,
		City:       addr.City,
		PostalCode: addr.PostalCode,
		Country:    addr.Country,
		IsDefault:  addr.IsDefault,
		CreatedAt:  timestamppb.New(addr.CreatedAt),
		UpdatedAt:  timestamppb.New(addr.UpdatedAt),
	}
}

func (s *UserServiceServer) toProtoWishlistItem(item *model.WishlistItem) *pb.WishlistItem {
	return &pb.WishlistItem{
		Id:         item.ID.String(),
		UserId:     item.UserID.String(),
		ProductId:  item.ProductID,
		AddedAt:    timestamppb.New(item.AddedAt),
	}
}

func (s *UserServiceServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	user, err := s.userService.GetUser(ctx, req.GetUserId())
	if err != nil {
		if err.Error() == "user not found" {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return s.toProtoUser(user), nil
}

func (s *UserServiceServer) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.User, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	input := &model.User{}
	if req.GetEmail() != "" {
		input.Email = req.GetEmail()
	}
	if req.GetPhone() != "" {
		input.Phone = req.GetPhone()
	}
	if req.GetFirstName() != "" {
		input.FirstName = req.GetFirstName()
	}
	if req.GetLastName() != "" {
		input.LastName = req.GetLastName()
	}
	if req.GetAvatarUrl() != "" {
		input.AvatarURL = req.GetAvatarUrl()
	}
	if req.GetRole() != "" {
		input.Role = req.GetRole()
	}

	user, err := s.userService.UpdateUser(ctx, req.GetUserId(), input)
	if err != nil {
		if err.Error() == "user not found" {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return s.toProtoUser(user), nil
}

func (s *UserServiceServer) AddAddress(ctx context.Context, req *pb.AddAddressRequest) (*pb.Address, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	input := &model.Address{
		Type:       req.GetType(),
		FullName:   req.GetFullName(),
		Line1:      req.GetLine1(),
		Line2:      req.GetLine2(),
		City:       req.GetCity(),
		PostalCode: req.GetPostalCode(),
		Country:    req.GetCountry(),
		IsDefault:  req.GetIsDefault(),
	}

	addr, err := s.addressService.AddAddress(ctx, req.GetUserId(), input)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return s.toProtoAddress(addr), nil
}

func (s *UserServiceServer) UpdateAddress(ctx context.Context, req *pb.UpdateAddressRequest) (*pb.Address, error) {
	if req.GetUserId() == "" || req.GetAddressId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and address_id are required")
	}

	input := &model.Address{}
	if req.GetType() != "" {
		input.Type = req.GetType()
	}
	if req.GetFullName() != "" {
		input.FullName = req.GetFullName()
	}
	if req.GetLine1() != "" {
		input.Line1 = req.GetLine1()
	}
	if req.GetLine2() != "" {
		input.Line2 = req.GetLine2()
	}
	if req.GetCity() != "" {
		input.City = req.GetCity()
	}
	if req.GetPostalCode() != "" {
		input.PostalCode = req.GetPostalCode()
	}
	if req.GetCountry() != "" {
		input.Country = req.GetCountry()
	}
	input.IsDefault = req.GetIsDefault()

	addr, err := s.addressService.UpdateAddress(ctx, req.GetUserId(), req.GetAddressId(), input)
	if err != nil {
		if err.Error() == "address not found" {
			return nil, status.Error(codes.NotFound, "address not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return s.toProtoAddress(addr), nil
}

func (s *UserServiceServer) DeleteAddress(ctx context.Context, req *pb.DeleteAddressRequest) (*pb.Empty, error) {
	if req.GetUserId() == "" || req.GetAddressId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and address_id are required")
	}

	if err := s.addressService.DeleteAddress(ctx, req.GetUserId(), req.GetAddressId()); err != nil {
		if err.Error() == "address not found" {
			return nil, status.Error(codes.NotFound, "address not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.Empty{}, nil
}

func (s *UserServiceServer) GetUserAddresses(ctx context.Context, req *pb.GetUserAddressesRequest) (*pb.AddressList, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	addresses, err := s.addressService.GetUserAddresses(ctx, req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	protoAddresses := make([]*pb.Address, len(addresses))
	for i := range addresses {
		protoAddresses[i] = s.toProtoAddress(&addresses[i])
	}

	return &pb.AddressList{Addresses: protoAddresses}, nil
}

func (s *UserServiceServer) AddToWishlist(ctx context.Context, req *pb.AddToWishlistRequest) (*pb.WishlistItem, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	item, err := s.wishlistService.AddToWishlist(ctx, req.GetUserId(), req.GetProductId())
	if err != nil {
		if err.Error() == "item already in wishlist" {
			return nil, status.Error(codes.AlreadyExists, "item already in wishlist")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return s.toProtoWishlistItem(item), nil
}

func (s *UserServiceServer) GetUserWishlist(ctx context.Context, req *pb.GetUserWishlistRequest) (*pb.WishlistItemList, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	items, err := s.wishlistService.GetUserWishlist(ctx, req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	protoItems := make([]*pb.WishlistItem, len(items))
	for i := range items {
		protoItems[i] = s.toProtoWishlistItem(&items[i])
	}

	return &pb.WishlistItemList{Items: protoItems}, nil
}

func (s *UserServiceServer) RemoveFromWishlist(ctx context.Context, req *pb.RemoveFromWishlistRequest) (*pb.Empty, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := s.wishlistService.RemoveFromWishlist(ctx, req.GetUserId(), req.GetProductId()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.Empty{}, nil
}
