package usercase

import (
	"go-api/model"
	"go-api/repository"
)

type ProductUseCase struct {
	repository repository.ProductRepository
}

func NewProductUsecase(repo repository.ProductRepository) ProductUseCase {
	return ProductUseCase{
		repository: repo,
	}
}

func (pu *ProductUseCase) GetProductById(id_product int) (*model.Product, error) {

	product, err := pu.repository.GetProductById(id_product)

	if err != nil {
		return nil, nil
	}

	return product, nil
}

func (pu *ProductUseCase) GetProducts() ([]model.Product, error) {
	return pu.repository.GetProducts()
}

func (pu *ProductUseCase) CreateProduct(product model.Product) (model.Product, error) {
	productId, err := pu.repository.CreateProduct(product)

	if err != nil {
		return model.Product{}, err
	}

	product.ID = productId

	return product, nil
}

func (pu *ProductUseCase) UpdateProduct(product model.Product) (model.Product, error) {

	product, err := pu.repository.UpdateProduct(product)

	if err != nil {
		return model.Product{}, err
	}

	return product, nil
}

func (pu *ProductUseCase) DeleteProduct(id_product int) error {

	err := pu.repository.DeleteProduct(id_product)

	if err != nil {
		return err
	}

	return nil
}
