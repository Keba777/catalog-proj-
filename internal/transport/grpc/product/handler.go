package product

import (
	"context"
	"fmt"
	"math/big"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/kaybee/catalog-proj/internal/app/product/contracts"
	"github.com/kaybee/catalog-proj/internal/app/product/domain"
	"github.com/kaybee/catalog-proj/internal/app/product/queries"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/activate_product"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/apply_discount"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/archive_product"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/create_product"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/deactivate_product"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/remove_discount"
	"github.com/kaybee/catalog-proj/internal/app/product/usecases/update_product"
	pb "github.com/kaybee/catalog-proj/proto/product/v1"
)

type CommandHandlers struct {
	CreateProduct     *create_product.Interactor
	UpdateProduct     *update_product.Interactor
	ApplyDiscount     *apply_discount.Interactor
	ActivateProduct   *activate_product.Interactor
	DeactivateProduct *deactivate_product.Interactor
	RemoveDiscount    *remove_discount.Interactor
	ArchiveProduct    *archive_product.Interactor
}

type Handler struct {
	pb.UnimplementedProductServiceServer
	commands CommandHandlers
	queries  contracts.ReadModel
}

func NewHandler(commands CommandHandlers, queries contracts.ReadModel) *Handler {
	return &Handler{
		commands: commands,
		queries:  queries,
	}
}

func (h *Handler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductResponse, error) {
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	appReq := create_product.Request{
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		BasePrice:   domain.NewMoney(h.parsePrice(req.BasePrice)),
	}

	id, err := h.commands.CreateProduct.Execute(ctx, appReq)
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &pb.CreateProductResponse{ProductId: id}, nil
}

func (h *Handler) ApplyDiscount(ctx context.Context, req *pb.ApplyDiscountRequest) (*pb.ApplyDiscountResponse, error) {
	percentage, _ := new(big.Rat).SetString(req.Percentage)
	if percentage != nil {
		percentage.Quo(percentage, big.NewRat(100, 1))
	}

	appReq := apply_discount.Request{
		ProductID:  req.ProductId,
		Percentage: percentage,
		StartDate:  req.StartDate.AsTime(),
		EndDate:    req.EndDate.AsTime(),
	}

	if err := h.commands.ApplyDiscount.Execute(ctx, appReq); err != nil {
		return nil, mapDomainError(err)
	}

	return &pb.ApplyDiscountResponse{}, nil
}

func (h *Handler) ActivateProduct(ctx context.Context, req *pb.ActivateProductRequest) (*pb.ActivateProductResponse, error) {
	if err := h.commands.ActivateProduct.Execute(ctx, req.Id); err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.ActivateProductResponse{}, nil
}

func (h *Handler) DeactivateProduct(ctx context.Context, req *pb.DeactivateProductRequest) (*pb.DeactivateProductResponse, error) {
	if err := h.commands.DeactivateProduct.Execute(ctx, req.Id); err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.DeactivateProductResponse{}, nil
}

func (h *Handler) RemoveDiscount(ctx context.Context, req *pb.RemoveDiscountRequest) (*pb.RemoveDiscountResponse, error) {
	if err := h.commands.RemoveDiscount.Execute(ctx, req.ProductId); err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.RemoveDiscountResponse{}, nil
}

func (h *Handler) ArchiveProduct(ctx context.Context, req *pb.ArchiveProductRequest) (*pb.ArchiveProductResponse, error) {
	if err := h.commands.ArchiveProduct.Execute(ctx, req.ProductId); err != nil {
		return nil, mapDomainError(err)
	}
	return &pb.ArchiveProductResponse{}, nil
}

func (h *Handler) parsePrice(m *pb.Money) (int64, int64) {
	if m == nil {
		return 0, 1
	}
	n, _ := new(big.Int).SetString(m.Numerator, 10)
	d, _ := new(big.Int).SetString(m.Denominator, 10)
	return n.Int64(), d.Int64()
}

func mapDomainError(err error) error {
	switch err {
	case domain.ErrProductNotFound:
		return status.Error(codes.NotFound, err.Error())
	case domain.ErrProductNotActive, domain.ErrProductArchived, domain.ErrInvalidDiscountPercentage, domain.ErrInvalidDiscountPeriod:
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func (h *Handler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	dto, err := h.queries.GetProduct(ctx, req.Id)
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &pb.GetProductResponse{
		Product: mapDTOToProto(dto),
	}, nil
}

func (h *Handler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	dtos, nextToken, err := h.queries.ListProducts(ctx, req.Category, int(req.PageSize), req.PageToken)
	if err != nil {
		return nil, mapDomainError(err)
	}

	var products []*pb.Product
	for _, d := range dtos {
		products = append(products, mapDTOToProto(d))
	}

	return &pb.ListProductsResponse{
		Products:      products,
		NextPageToken: nextToken,
	}, nil
}

func mapDTOToProto(d *queries.ProductDTO) *pb.Product {
	p := &pb.Product{
		Id:          d.ID,
		Name:        d.Name,
		Description: d.Description,
		Category:    d.Category,
		BasePrice: &pb.Money{
			Numerator:   fmt.Sprintf("%d", d.BasePrice.Numerator),
			Denominator: fmt.Sprintf("%d", d.BasePrice.Denominator),
		},
		EffectivePrice: &pb.Money{
			Numerator:   fmt.Sprintf("%d", d.EffectivePrice.Numerator),
			Denominator: fmt.Sprintf("%d", d.EffectivePrice.Denominator),
		},
		Status:    d.Status,
		CreatedAt: timestamppb.New(d.CreatedAt),
		UpdatedAt: timestamppb.New(d.UpdatedAt),
	}

	if d.Discount != nil {
		p.ActiveDiscount = &pb.Discount{
			Percentage: d.Discount.Percentage.FloatString(10),
			StartDate:  timestamppb.New(d.Discount.StartDate),
			EndDate:    timestamppb.New(d.Discount.EndDate),
		}
	}

	return p
}
