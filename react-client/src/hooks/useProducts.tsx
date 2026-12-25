import { useQuery } from '@tanstack/react-query'
import axios from 'axios'
import type { QueryConfig } from './useQueryConfig'
import { ApiResponse } from 'src/types/api.type'
import { ProductResponse, ProductResponseWithPagination } from 'src/types/product.type'

const mockUrl = '/api/products'

const fetchProducts = async (params?: QueryConfig) => {
  const response = await axios.get<ProductResponseWithPagination>(mockUrl, { params })
  return response.data
}

const useProducts = (params?: QueryConfig) => {
  return useQuery({
    queryKey: ['productsHome', params],
    queryFn: () => fetchProducts(params),
    keepPreviousData: true
  })
}

export const useProductDetail = (id: number) => {
  return useQuery({
    queryKey: ['productDetail', id],
    queryFn: async () => {
      if (isNaN(id)) throw new Error('Invalid product id')
      const res = await axios.get<ApiResponse<ProductResponse>>(`${mockUrl}/${id}`)
      return res.data.data
    },
    enabled: !isNaN(id)
  })
}

export default useProducts
