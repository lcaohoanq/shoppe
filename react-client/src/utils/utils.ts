import axios, { AxiosError } from 'axios'
import config from 'src/constants/config'
import HttpStatusCode from 'src/constants/httpStatusCode.enum'
import userImage from 'src/assets/images/user.svg'
import { ErrorResponse } from 'src/types/utils.type'
import { Product, ProductResponse } from 'src/types/product.type'
import { ProductImageReponse } from 'src/types/productimage.type'

export function isAxiosError<T>(error: unknown): error is AxiosError<T> {
  // eslint-disable-next-line import/no-named-as-default-member
  return axios.isAxiosError(error)
}

export function isAxiosUnprocessableEntityError<FormError>(error: unknown): error is AxiosError<FormError> {
  return isAxiosError(error) && error.response?.status === HttpStatusCode.UnprocessableEntity
}

export function isAxiosUnauthorizedError<UnauthorizedError>(error: unknown): error is AxiosError<UnauthorizedError> {
  return isAxiosError(error) && error.response?.status === HttpStatusCode.Unauthorized
}

export function isAxiosExpiredTokenError<UnauthorizedError>(error: unknown): error is AxiosError<UnauthorizedError> {
  return (
    isAxiosUnauthorizedError<ErrorResponse<{ name: string; message: string }>>(error) &&
    error.response?.data?.data?.name === 'EXPIRED_TOKEN'
  )
}

export function formatCurrency(currency: number) {
  return new Intl.NumberFormat('de-DE').format(currency)
}

export function formatNumberToSocialStyle(value: number) {
  return new Intl.NumberFormat('en', {
    notation: 'compact',
    maximumFractionDigits: 1
  })
    .format(value)
    .replace('.', ',')
    .toLowerCase()
}

export const rateSale = (original: number, sale: number) => Math.round(((original - sale) / original) * 100) + '%'

const removeSpecialCharacter = (str: string) =>
  // eslint-disable-next-line no-useless-escape
  str.replace(/!|@|%|\^|\*|\(|\)|\+|\=|\<|\>|\?|\/|,|\.|\:|\;|\'|\"|\&|\#|\[|\]|~|\$|_|`|-|{|}|\||\\/g, '')

export const generateNameId = ({ name, id }: { name: string; id: string }) => {
  return removeSpecialCharacter(name).replace(/\s/g, '-') + `-i-${id}`
}

export const getIdFromNameId = (nameId: string) => {
  const arr = nameId.split('-i-')
  return arr[arr.length - 1]
}

export const getRandomProductImage = (product: ProductResponse, isMock: boolean) => {
  const image = product.images?.[0]?.media_meta.image_url
  if (image?.startsWith('/categories/')) return image
  if (isMock) {
    if (product.images && product.images.length > 0) {
      return `https://raw.githubusercontent.com/lcaohoanq/shoppe/refs/heads/develop/spcserver/springboot/uploads/${product.images[0].media_meta.image_url}`
    }
  } else {
    // Check if the product has images
    if (product.images && product.images.length > 0) {
      // Return the first image's URL
      return `${config.baseUrl}/assets/images/${product.images[0].media_meta.image_url}`
    }
  }

  // Fallback to a default image or empty string
  return 'https://down-vn.img.susercontent.com/file/vn-11134207-7qukw-lf8dkbwetifeee@resize_w450_nl.webp' // or you could use a default placeholder image URL
}

export const convertToCallAssets = (imgUrl: string) => {
  if (imgUrl?.startsWith('/categories/')) return imgUrl
  return imgUrl != null
    ? `${config.baseUrl}assets/images/${imgUrl}`
    : 'https://support.heberjahiz.com/hc/article_attachments/21013076295570'
}

export const getAvatarUrl = (avatarName?: string) => (avatarName ? `${config.baseUrl}images/${avatarName}` : userImage)
