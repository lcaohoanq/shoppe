# Shopee Clone Cross-Platform [Web, Mobile]

## Preview

![image](https://github.com/user-attachments/assets/4092d3d0-ca1b-49d0-8b09-dab0c9ab0e1e)

![image](https://github.com/user-attachments/assets/8843fbc3-1375-46a6-b307-02ab6981d709)

## Chạy thử giao diện

Xem [hướng dẫn chạy demo](react-client/README.md) để mở `/demo` hoặc `/demo/home`
với tài khoản và đơn hàng mẫu. MSW xử lý yêu cầu ngay trên trình duyệt.

## Chạy backend Go với Chi

Backend dùng Chi v5 để định tuyến HTTP trên nền `net/http`. Các tuyến tài khoản, giỏ hàng và đơn hàng dùng chung middleware xác thực JWT.

### Chạy React, API và PostgreSQL bằng Docker Compose

Từ thư mục gốc, chạy lệnh sau để khởi động môi trường phát triển. Chỉ cần Docker và Docker Compose có hỗ trợ Watch với `action: sync` và `action: rebuild`.

```sh
docker compose -f docker-compose-dev.yml up --build --watch
```

Mở [React](http://localhost:4000) hoặc [bản demo](http://localhost:4000/demo). Compose dùng `react-client/Dockerfile.dev` để chạy Vite. Khi dùng `--watch`, Compose đồng bộ mã nguồn React vào container và build lại khi thay đổi `package.json` hoặc `pnpm-lock.yaml`. Android chạy riêng.

Compose dùng `backend/Dockerfile` để biên dịch Go và tạo image cho API. Khi PostgreSQL 18 sẵn sàng, container `api` chạy migration, nạp dữ liệu mẫu và mở API tại `http://localhost:8080/api/v1`. Lần đầu có thể mất vài phút để tải thư viện. Khi sửa mã trong `backend/`, Compose build lại image và tạo lại container API.

```sh
# Chạy nền nếu không cần tự khởi động lại khi sửa mã
docker compose -f docker-compose-dev.yml up -d --build --wait
docker compose -f docker-compose-dev.yml logs -f api

# Dừng và giữ lại dữ liệu
docker compose -f docker-compose-dev.yml down
```

React, PostgreSQL và API chỉ mở cổng trên máy cục bộ. Dữ liệu PostgreSQL và ảnh đại diện được lưu trong các volume riêng. Có thể đặt `CLIENT_ORIGIN` và `JWT_SECRET` trong tệp `.env` ở thư mục gốc. Đặt khóa ngẫu nhiên cố định từ 32 byte để JWT vẫn dùng được sau khi sửa mã.

### Chạy bản production bằng Docker Compose

Từ thư mục gốc, đặt `POSTGRES_PASSWORD` và `JWT_SECRET` trong môi trường hoặc tệp `.env` đã được Git bỏ qua. Chạy `openssl rand -hex 32` hai lần để tạo hai giá trị riêng và giữ nguyên chúng giữa các lần triển khai. Đặt `CLIENT_ORIGIN` theo địa chỉ công khai nếu dùng tên miền riêng.

```sh
docker compose -f docker-compose-prod.yml up -d --build --wait
curl http://localhost:4000/api/v1/health
docker compose -f docker-compose-prod.yml down
```

Hai image ứng dụng dùng Distroless với UID 65532. Caddy phục vụ React tại `127.0.0.1:4000` và chuyển tiếp `/api/*` đến Go. Dừng frontend dev trước khi dùng cùng cổng. Khi triển khai công khai, đặt reverse proxy HTTPS phía trước cổng này. API và PostgreSQL chỉ chạy trong mạng Docker.

Compose dùng volume riêng cho production. Dịch vụ `migrate` chạy một lần trước khi API khởi động. Cơ sở dữ liệu mới không có sản phẩm mẫu. Nếu cần dữ liệu mẫu, chạy `docker compose -f docker-compose-prod.yml exec api /usr/local/bin/shoppe seed` khi API đang chạy.

### Chạy Go trực tiếp trên máy

Cần Go 1.26 trở lên, Make và Docker Compose với tùy chọn `--wait`.
Nếu đã có PostgreSQL, hãy đặt `DATABASE_URL` trỏ đến cơ sở dữ liệu trống và bỏ qua `make db-up`.

```sh
cd backend
make db-up
make migrate
make seed
make test
make dev
```

Sau khi tạo bảng bằng Goose, có thể dùng `make run` hoặc `go run ./cmd/api` thay cho `make dev`.
Kiểm tra từ một cửa sổ terminal khác.

```sh
curl http://localhost:8080/api/v1/health
curl 'http://localhost:8080/api/v1/products?limit=2&sort_by=price&order=asc'
```

- `make db-up` chỉ khởi động PostgreSQL 18 trên `127.0.0.1:5432`. Nếu đang chạy API bằng Compose, hãy chạy `docker compose -f docker-compose-dev.yml stop api` từ thư mục gốc trước khi chạy `make dev` để giải phóng cổng 8080.
- Bộ dữ liệu mẫu gồm 27 danh mục, 286 danh mục con, 500 sản phẩm và 3 bản ghi ảnh. Kho mã chỉ có tệp ảnh đầu tiên của sản phẩm 1. Chạy lại `make seed` không ghi đè tồn kho hoặc tạo tài khoản, giỏ hàng hay đơn hàng.
- Ứng dụng đọc biến môi trường trực tiếp. Xem [giá trị mặc định](backend/.env.example). Để tùy chỉnh, sao chép thành `backend/.env`, chỉnh sửa rồi chạy `set -a && . ./.env && set +a` trong thư mục `backend`. Nếu bỏ trống `JWT_SECRET`, mỗi lần khởi động sẽ tạo khóa mới. Dùng khóa ngẫu nhiên ít nhất 32 byte để giữ hiệu lực JWT qua các lần khởi động.
- `make test` chạy kiểm thử và `go vet ./...`. Các kiểm thử PostgreSQL tạo và xóa schema riêng, cần quyền CREATE trên cơ sở dữ liệu. Có thể đặt `TEST_DATABASE_URL` để chọn cơ sở dữ liệu kiểm thử. Khi chạy trực tiếp `go test ./...` mà thiếu biến này, Go bỏ qua kiểm thử tích hợp.
- Một số màn hình React vẫn dùng mock hoặc địa chỉ dịch vụ cũ. Chế độ demo tiếp tục chạy độc lập.

### Kiến trúc backend và sqlc

Backend là một ứng dụng Go duy nhất với sáu mô-đun trong `backend/internal/modules` gồm `auth`, `user`, `category`, `product`, `cart` và `order`. Điểm vào `cmd/api` đọc cấu hình, khởi tạo các dịch vụ và quản lý vòng đời máy chủ. `internal/app` nối các phụ thuộc và đăng ký tuyến Chi. `internal/platform` xử lý JSON, CORS, xác thực JWT và khôi phục khi có panic.

Mỗi yêu cầu đi theo luồng **Handler → Service → Repository → sqlc**. Handler kiểm tra đầu vào, service áp dụng quy tắc nghiệp vụ và điều phối giao dịch, repository gọi truy vấn qua pgx. Các interface trong `ports.go` cho phép kiểm thử bằng repository giả. Auth lấy thông tin tài khoản qua interface của người dùng. Cart đọc lịch sử mua hàng qua dịch vụ order.

Goose đọc migration từ `internal/database/migrations`. Khi thay đổi truy vấn trong `internal/database/queries` hoặc schema, chạy các lệnh sau từ `backend/` với sqlc v1.30.0 trong `PATH`.

```sh
make generate
make test
```

Đưa cả mã sinh trong `internal/database/db` vào Git cùng thay đổi SQL. Không sửa trực tiếp các tệp này. Chạy API và build Docker không cần cài sqlc.

### Kiểm thử backend trên GitHub Actions

[Backend CI](.github/workflows/backend.yml) chạy khi push hoặc mở và cập nhật pull request có thay đổi trong `backend/`, `bruno/`, `docker-compose.yml` hoặc chính workflow. Có thể chạy thủ công từ tab **Actions**. Hai job chạy song song.

- **Go checks and unit tests** kiểm tra định dạng Go, sinh lại mã bằng sqlc v1.30.0 để so sánh với Git, chạy `go vet` và kiểm thử không cần PostgreSQL.
- **PostgreSQL and API integration** build API, chờ Compose hoàn tất migration và nạp dữ liệu, chạy bộ kiểm thử Go với `-race` trên PostgreSQL 18 rồi gọi đủ 21 yêu cầu Bruno. Job in log khi lỗi và dọn các volume kiểm thử khi kết thúc.

Từ thư mục gốc, có thể chạy riêng từng bước trên máy. Dùng cơ sở dữ liệu thử nghiệm vì Bruno tạo tài khoản, tải ảnh và trừ tồn kho khi đặt hàng.

```sh
make -C backend test-unit
docker compose up -d --build --wait
TEST_DATABASE_URL='postgres://shoppe:shoppe@127.0.0.1:5432/shoppe?sslmode=disable' make -C backend test-integration
# Cần Bruno CLI 4.4.0 trong PATH
bash bruno/test.sh
```

`test-integration` yêu cầu `TEST_DATABASE_URL` để tránh bỏ qua kiểm thử PostgreSQL. Script Bruno dùng hai tài khoản riêng cho luồng đặt hàng và xóa sản phẩm. Đặt `BASE_URL` nếu API chạy ở địa chỉ khác, bao gồm cả tiền tố `/api/v1`.

### REST API

Đường dẫn gốc là `http://localhost:8080/api/v1`. Dữ liệu trả về nằm trong trường `data`.
Đăng ký hoặc đăng nhập bằng email và mật khẩu. Gửi `Authorization: Bearer <access_token>` cho các thao tác tài khoản và giỏ hàng.
JWT có hiệu lực 15 phút. Refresh token có hiệu lực 30 ngày. Đăng xuất thu hồi phiên hiện tại, đổi mật khẩu thu hồi mọi phiên.

| Phương thức và đường dẫn | Nội dung |
|---|---|
| POST `/auth/register`, `/auth/login` | `{"email":"buyer@example.com","password":"example123"}` |
| POST `/refresh-access-token` | `{"refresh_token":"..."}` |
| POST `/auth/logout` | Đăng xuất |
| GET `/me`, PATCH `/user` | Xem hoặc sửa tên, địa chỉ, điện thoại, giới tính, ngày sinh |
| PATCH `/auth/change-password` | `password` và `new_password` |
| POST `/user/upload-avatar` | Trường multipart `image`, JPEG hoặc PNG tối đa 1 MiB. Xem tại `/images/{file}` |
| GET `/categories` | Danh mục và danh mục con |
| GET `/products`, `/products/{id}` | Lọc bằng `name`, `category`, `exclude`, `price_min`, `price_max`, `rating_filter`. Phân trang bằng `page`, `limit`. Sắp xếp bằng `sort_by` và `order` |
| GET `/carts?status=-1` | Giỏ hàng (-1), tất cả đơn hàng (0) hoặc từng trạng thái (1–5) |
| POST `/carts/add-to-cart` | `{"product_id":"1","quantity":2}` |
| PUT `/carts/update-purchase` | `{"product_id":"1","buy_count":1}` |
| DELETE `/carts` | Mảng các giá trị `_id` của mục trong giỏ |
| POST `/carts/buy-products` | `[{"product_id":"1","buy_count":1}]`. Giao dịch lưu giá bằng VND, trừ tồn kho và cập nhật giỏ hàng |

## Chức năng trong dự án

- Authentication module: Quản lý bằng JWT

  - Đăng ký
  - Đăng nhập
  - Đăng xuất

- Trang danh sách sản phẩm:

  - Có phân trang
  - Sort (sắp xếp) theo từng thuộc tính sản phẩm
  - filter nâng cao theo từng thuộc tính sản phẩm
  - Tìm kiếm sản phẩm

- Trang chi tiết sản phẩm:

  - Hiển thị thông tin chi tiết
  - Ảnh hiển thị theo slider + hover zoom effect
  - Mô tả thì hiển thị rich text dạng WYSIWYG HTML
  - Có chức năng mua hàng

- Giỏ hàng

  - Quản lý đơn hàng: Thêm, sửa, xóa sản phẩm
  - Mua hàng

- Quản lý Profile khách hàng

  - Update thông tin cá nhân
  - Upload Avatar
  - Đổi mật khẩu
  - Xem tình trạng đơn hàng

## Công nghệ sử dụng

- UI / CSS Library: Tailwindcss + HeadlessUI
- State Management: React Query cho async state và React Context cho state thường
- Form Management: React Hook Form
- Router: React Router
- Build tool: Vite
- API: Rest API dựa trên server mình cung cấp sẵn
- Hỗ trợ đa ngôn ngữ với react.i18next
- Hỗ trợ SEO với React Helmet
- Mô hình hóa các component với story book
- Unit Test
- Và còn nhiều thứ nữa khi làm chúng ta sẽ áp dụng...

## Cài đặt package cho dự án Vite React TS

### Cài các depedency

### Bộ ESLint và Prettier trước

> Chúng ta sẽ cài hơi nhiều package 1 tí vì chúng ta setup từ đầu, còn Create React App setup sẵn 1 số thứ về ESLint rồi.

Dưới đây là những depedency mà chúng ta cần cài

- ESLint: linter (bộ kiểm tra lỗi) chính

- Prettier: code formatter chính

- @typescript-eslint/eslint-plugin: ESLint plugin cung cấp các rule cho Typescript

- @typescript-eslint/parser: Parser cho phép ESLint kiểm tra lỗi Typescript.

- eslint-config-prettier: Bộ config ESLint để vô hiệu hóa các rule của ESLint mà xung đột với Prettier.

- eslint-plugin-import: Để ESLint hiểu về cú pháp `import...` trong source code.

- eslint-plugin-jsx-a11y: Kiểm tra các vấn đề liên quan đến accessiblity (Tính thân thiện website, ví dụ cho thiết bị máy đọc sách).

- eslint-plugin-react: Các rule ESLint cho React

- eslint-plugin-prettier: Dùng thêm 1 số rule Prettier cho ESLint

- prettier-plugin-tailwindcss: Sắp xếp class tailwindcss

- eslint-plugin-react-hooks: ESLint cho React hook

Chạy câu lệnh dưới đây

```bash
yarn add eslint prettier @typescript-eslint/eslint-plugin @typescript-eslint/parser eslint-config-prettier eslint-plugin-import eslint-plugin-jsx-a11y eslint-plugin-react eslint-plugin-prettier prettier-plugin-tailwindcss eslint-plugin-react-hooks -D
```

Cấu hình ESLint

Tạo file `.eslintrc.cjs` tại thư mục root

```js
/* eslint-disable @typescript-eslint/no-var-requires */
const path = require('path')

module.exports = {
  extends: [
    // Chúng ta sẽ dùng các rule mặc định từ các plugin mà chúng ta đã cài.
    'eslint:recommended',
    'plugin:react/recommended',
    'plugin:react-hooks/recommended',
    'plugin:import/recommended',
    'plugin:import/typescript',
    'plugin:jsx-a11y/recommended',
    'plugin:@typescript-eslint/recommended',
    // Disable các rule mà eslint xung đột với prettier.
    // Để cái này ở dưới để nó override các rule phía trên!.
    'eslint-config-prettier',
    'prettier'
  ],
  plugins: ['prettier'],
  settings: {
    react: {
      // Nói eslint-plugin-react tự động biết version của React.
      version: 'detect'
    },
    // Nói ESLint cách xử lý các import
    'import/resolver': {
      node: {
        paths: [path.resolve(__dirname, '')],
        extensions: ['.js', '.jsx', '.ts', '.tsx']
      }
    }
  },
  env: {
    node: true
  },
  rules: {
    // Tắt rule yêu cầu import React trong file jsx
    'react/react-in-jsx-scope': 'off',
    // Cảnh báo khi thẻ <a target='_blank'> mà không có rel="noreferrer"
    'react/jsx-no-target-blank': 'warn',
    // Tăng cường một số rule prettier (copy từ file .prettierrc qua)
    'prettier/prettier': [
      'warn',
      {
        arrowParens: 'always',
        semi: false,
        trailingComma: 'none',
        tabWidth: 2,
        endOfLine: 'auto',
        useTabs: false,
        singleQuote: true,
        printWidth: 120,
        jsxSingleQuote: true
      }
    ]
  }
}
```

Tạo file `.eslintignore`

```json
node_modules/
dist/
```

Tạo file `.prettierrc`

```json
{
  "arrowParens": "always",
  "semi": false,
  "trailingComma": "none",
  "tabWidth": 2,
  "endOfLine": "auto",
  "useTabs": false,
  "singleQuote": true,
  "printWidth": 120,
  "jsxSingleQuote": true
}
```

Tạo file `.prettierignore`

```json
node_modules/
dist/
```

Thêm script mới vào `package.json`

```json
  "scripts": {
    ...
    "lint": "eslint --ext ts,tsx src/",
    "lint:fix": "eslint --fix --ext ts,tsx src/",
    "prettier": "prettier --check \"src/**/(*.tsx|*.ts|*.css|*.scss)\"",
    "prettier:fix": "prettier --write \"src/**/(*.tsx|*.ts|*.css|*.scss)\""
  },
```

### Cài editorconfig

Tạo file `.editorconfig` ở thư mục root

```EditorConfig
[*]
indent_size = 2
indent_style = space
```

### Cấu hình tsconfig.json

Set `"target": "ES2015"` và `"baseUrl": "."` trong `compilerOptions`

### Cài tailwindcss

Cài các package dưới đây: Tham khảo [https://tailwindcss.com/docs/guides/vite](https://tailwindcss.com/docs/guides/vite)

```bash
yarn add -D tailwindcss postcss autoprefixer
npx tailwindcss init -p
```

Cấu hình file config

```js
/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {}
  },
  plugins: []
}
```

Thêm vào file `src/index.css`

```css
@tailwind base;
@tailwind components;
@tailwind utilities;
```

### Cấu hình vite config

Cài package `@types/node` để sử dụng node js trong file ts không bị lỗi

```bash
yarn add -D @types/node
```

file `vite.config.ts`

```ts
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000
  },
  css: {
    devSourcemap: true
  },
  resolve: {
    alias: {
      src: path.resolve(__dirname, './src')
    }
  }
})
```

### Cài extension và setup VS Code

Các Extension nên cài

- ESLint

- Prettier - Code formatter

- Tailwindcss

- EditorConfig for VS Code

Cấu hình VS Code

- Bật Format On Save
- Chọn Default Formatter là Prettier

> Có 3 môi trường khi làm việc
>
> 1. Môi trường VS Code, khi chúng ta đưa chuột vào click thì chạy đến đúng file
> 2. Môi trường ES Lint
> 3. Môi trường Terminal\*

## Ghi chú code

Code xóa các ký tự đặc biệt trên bàn phím

```ts
export const removeSpecialCharacter = (str: string) =>
  // eslint-disable-next-line no-useless-escape
  str.replace(
    /!|@|%|\^|\*|\(|\)|\+|\=|\<|\>|\?|\/|,|\.|\:|\;|\'|\"|\&|\#|\[|\]|~|\$|_|`|-|{|}|\||\\/g,
    ''
  )
```

Sữa lỗi Tailwindcss Extension không gợi ý class

Các bạn thêm đoạn code này vào `settings.json` của VS Code

```json
{
  //...
  "tailwindCSS.experimental.classRegex": ["[a-zA-Z]*class[a-zA-Z]*='([^']+)'"]
}
```
