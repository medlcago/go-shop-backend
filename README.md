# Go Shop Backend

## API Reference

### Auth

| Method | Endpoint                                | Description                        |
|--------|-----------------------------------------|------------------------------------|
| POST   | `/api/v1/auth/register`                 | Register                           |
| POST   | `/api/v1/auth/login`                    | Login                              |
| POST   | `/api/v1/auth/refresh`                  | Refresh token                      |
| POST   | `/api/v1/auth/setup-2fa`                | Setup 2FA (auth)                   |
| POST   | `/api/v1/auth/confirm-2fa`              | Confirm 2FA (auth)                 |
| POST   | `/api/v1/auth/disable-2fa`              | Disable 2FA (auth)                 |
| POST   | `/api/v1/auth/passkeys/register/begin`  | Begin passkey registration (auth)  |
| POST   | `/api/v1/auth/passkeys/register/finish` | Finish passkey registration (auth) |
| POST   | `/api/v1/auth/passkeys/login/begin`     | Begin passkey login                |
| POST   | `/api/v1/auth/passkeys/login/finish`    | Finish passkey login               |
| GET    | `/api/v1/auth/passkeys`                 | Get user passkeys (auth)           |
| PUT    | `/api/v1/auth/passkeys/:id/name`        | Update passkey name (auth)         |
| DELETE | `/api/v1/auth/passkeys/:id`             | Delete passkey (auth)              |

### Users

| Method | Endpoint                                   | Description                         |
|--------|--------------------------------------------|-------------------------------------|
| GET    | `/api/v1/users/me`                         | Get current user (auth)             |
| POST   | `/api/v1/users/me/send-email-confirmation` | Send email confirmation code (auth) |
| POST   | `/api/v1/users/me/confirm-email`           | Confirm email address (auth)        |
| POST   | `/api/v1/users/me/change-password`         | Change password (auth)              |

### Uploads

| Method | Endpoint                  | Description                                 |
|--------|---------------------------|---------------------------------------------|
| POST   | `/api/v1/uploads/signurl` | Generate a presigned upload URL (auth)      |
| POST   | `/api/v1/uploads/attach`  | Attach an uploaded file to an entity (auth) |

### Products

| Method | Endpoint                  | Description           |
|--------|---------------------------|-----------------------|
| GET    | `/api/v1/products`        | List products         |
| GET    | `/api/v1/products/:id`    | Get product           |
| GET    | `/api/v1/products/search` | Search products       |
| POST   | `/api/v1/products`        | Create product (auth) |
| PATCH  | `/api/v1/products/:id`    | Update product (auth) |

### Orders

| Method | Endpoint                           | Description                       |
|--------|------------------------------------|-----------------------------------|
| GET    | `/api/v1/orders`                   | List my orders                    |
| GET    | `/api/v1/orders/:id`               | Get order details                 |
| POST   | `/api/v1/orders`                   | Create order                      |
| POST   | `/api/v1/orders/:id/items`         | Add item                          |
| DELETE | `/api/v1/orders/:id/items/:itemID` | Remove item                       |
| DELETE | `/api/v1/orders/:id/items`         | Clear Items                       |
| POST   | `/api/v1/orders/:id/promocode`     | Apply or replace promocode (auth) |
| DELETE | `/api/v1/orders/:id/promocode`     | Remove promocode (auth)           |
| POST   | `/api/v1/orders/:id/checkout`      | Checkout order (auth)             |
| POST   | `/api/v1/orders/:id/cancel`        | Cancel order (auth)               |

### Categories

| Method | Endpoint                 | Description        |
|--------|--------------------------|--------------------|
| GET    | `/api/v1/categories`     | List categories    |
| GET    | `/api/v1/categories/:id` | List subcategories |

### Payments

| Method | Endpoint                                    | Description                                       |
|--------|---------------------------------------------|---------------------------------------------------|
| POST   | `/api/v1/payments`                          | Create payment (auth)                             |
| GET    | `/api/v1/payments/user-methods`             | Get user payment methods (auth)                   |
| PUT    | `/api/v1/payments/user-methods/:id/default` | Set default payment method (auth)                 |
| DELETE | `/api/v1/payments/user-methods/:id`         | Delete payment method (auth)                      |
| GET    | `/api/v1/payments/webhook/yookassa`         | Yookassa Webhook (yookassa IP whitelist, no auth) |

### Wishlists

| Method | Endpoint                                         | Description                      |
|--------|--------------------------------------------------|----------------------------------|
| GET    | `/api/v1/wishlists`                              | My wishlists (auth)              |
| GET    | `/api/v1/wishlists/:wishlistID`                  | Get wishlist details (auth)      |
| POST   | `/api/v1/wishlists`                              | Create wishlist (auth)           |
| PATH   | `/api/v1/wishlists/:wishlistID`                  | Update wishlist (auth)           |
| POST   | `/api/v1/wishlists/:wishlistID/regenerate-token` | Regenerate share token (auth)    |
| POST   | `/api/v1/wishlists/:wishlistID/items`            | Add item to wishlist (auth)      |
| PATCH  | `/api/v1/wishlists/:wishlistID/items/:itemID`    | Update item in wishlist (auth)   |
| DELETE | `/api/v1/wishlists/:wishlistID/items/:itemID`    | Remove item from wishlist (auth) |
| GET    | `/api/v1/wishlists/shared/:token`                | Get shared wishlist by token     |

### Addresses

| Method | Endpoint                               | Description                         |
|--------|----------------------------------------|-------------------------------------|
| POST   | `/api/v1/addresses`                    | Create address (auth)               |
| GET    | `/api/v1/addresses`                    | List of the user's addresses (auth) |
| GET    | `/api/v1/addresses/:addressID`         | Get address (auth)                  |
| PUT    | `/api/v1/addresses/:addressID`         | Update address (auth)               |
| DELETE | `/api/v1/addresses/:addressID`         | Delete address (auth)               |
| PUT    | `/api/v1/addresses/:addressID/default` | Set default address (auth)          |

### Favorites

| Method | Endpoint                       | Description                                          |
|--------|--------------------------------|------------------------------------------------------|
| PUT    | `/api/v1/favorites/:productID` | Add product to favorites (auth)                      |
| DELETE | `/api/v1/favorites/:productID` | Remove product from favorites (auth)                 |
| GET    | `/api/v1/favorites`            | Favorites list (auth)                                |
| GET    | `/api/v1/favorites/:productID` | Check if the product is in the favorites list (auth) |

### Other

| Method | Endpoint   | Description                  |
|--------|------------|------------------------------|
| GET    | `/metrics` | Prometheus metrics           |
| GET    | `/swagger` | Swagger docs (dev mode only) |