# Database Dictionary

This dictionary follows the GORM structs in `models/` and the model list passed to `AutoMigrate` in `infra/database.go`.
Nullable/default/unique/index metadata is read from the GORM field tags. A column named `*_id` is marked as a foreign key only when a GORM association creates that constraint.

Tables: 38.

## `roles` (Role)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `name` | `varchar(50)` | No | UNIQUE | `—` | Name. |
| `description` | `varchar(255)` | Yes | — | `—` | Description. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |

## `permissions` (Permission)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `code` | `varchar(100)` | No | UNIQUE | `—` | Code. |
| `description` | `varchar(255)` | Yes | — | `—` | Description. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |

## `role_permissions` (RolePermission)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `role_id` | `bigint` | No | PK, FK -> roles.id | `—` | Role id. |
| `permission_id` | `bigint` | No | PK, FK -> permissions.id | `—` | Permission id. |

## `users` (User)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `full_name` | `varchar(150)` | No | — | `—` | Full name. |
| `email_address` | `varchar(255)` | No | UNIQUE | `—` | Email address. |
| `password` | `varchar(255)` | No | — | `—` | BCrypt password hash; never returned by API. |
| `active` | `boolean` | Yes | — | `true` | Whether this record is active. |
| `last_login_at` | `timestamp with time zone` | Yes | — | `—` | Last login at. |
| `created_by_id` | `bigint` | Yes | — | `—` | Created by id. |
| `updated_by_id` | `bigint` | Yes | — | `—` | Updated by id. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |
| `deleted_at` | `timestamp with time zone` | Yes | INDEX | `—` | Soft deletion timestamp; NULL means active. |

## `user_roles` (UserRole)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `user_id` | `bigint` | No | PK, FK -> users.id | `—` | User id. |
| `role_id` | `bigint` | No | PK, FK -> roles.id | `—` | Role id. |

## `refresh_tokens` (RefreshToken)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `user_id` | `bigint` | No | INDEX | `—` | User id. |
| `token_hash` | `varchar(64)` | No | UNIQUE | `—` | SHA-256 token hash; raw token is not stored. |
| `expires_at` | `timestamp with time zone` | No | — | `—` | Expires at. |
| `revoked_at` | `timestamp with time zone` | Yes | — | `—` | Revoked at. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |

## `login_activities` (LoginActivity)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `user_id` | `bigint` | Yes | INDEX | `—` | User id. |
| `ip_address` | `varchar(64)` | Yes | — | `—` | Ip address. |
| `user_agent` | `varchar(500)` | Yes | — | `—` | User agent. |
| `success` | `boolean` | Yes | — | `—` | Success. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |

## `password_resets` (PasswordReset)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `user_id` | `bigint` | Yes | INDEX | `—` | User id. |
| `token_hash` | `varchar(64)` | Yes | UNIQUE | `—` | SHA-256 token hash; raw token is not stored. |
| `expires_at` | `timestamp with time zone` | Yes | — | `—` | Expires at. |
| `used_at` | `timestamp with time zone` | Yes | — | `—` | Used at. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |

## `categories` (Category)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `name` | `varchar(150)` | No | UNIQUE | `—` | Name. |
| `description` | `text` | Yes | — | `—` | Description. |
| `parent_id` | `bigint` | Yes | FK -> categories.id, INDEX | `—` | Parent id. |
| `active` | `boolean` | Yes | — | `true` | Whether this record is active. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |
| `deleted_at` | `timestamp with time zone` | Yes | INDEX | `—` | Soft deletion timestamp; NULL means active. |

## `brands` (Brand)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `name` | `varchar(150)` | No | UNIQUE | `—` | Name. |
| `description` | `text` | Yes | — | `—` | Description. |
| `active` | `boolean` | Yes | — | `true` | Whether this record is active. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |
| `deleted_at` | `timestamp with time zone` | Yes | INDEX | `—` | Soft deletion timestamp; NULL means active. |

## `unit_of_measures` (UnitOfMeasure)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `name` | `varchar(100)` | No | UNIQUE | `—` | Name. |
| `abbreviation` | `varchar(20)` | No | UNIQUE | `—` | Abbreviation. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |

## `products` (Product)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `sku` | `varchar(100)` | No | UNIQUE | `—` | Sku. |
| `barcode` | `varchar(100)` | Yes | UNIQUE | `—` | Barcode. |
| `name` | `varchar(200)` | No | INDEX | `—` | Name. |
| `description` | `text` | Yes | — | `—` | Description. |
| `category_id` | `bigint` | Yes | FK -> categories.id, INDEX | `—` | Category id. |
| `brand_id` | `bigint` | Yes | FK -> brands.id, INDEX | `—` | Brand id. |
| `unit_id` | `bigint` | No | FK -> unit_of_measures.id | `—` | Unit id. |
| `purchase_price` | `numeric(18,4)` | No | — | `—` | Purchase price. |
| `selling_price` | `numeric(18,4)` | No | — | `—` | Selling price. |
| `minimum_stock` | `numeric(18,4)` | Yes | — | `0` | Minimum stock. |
| `maximum_stock` | `numeric(18,4)` | Yes | — | `0` | Maximum stock. |
| `reorder_level` | `numeric(18,4)` | Yes | — | `0` | Reorder level. |
| `reorder_quantity` | `numeric(18,4)` | Yes | — | `0` | Reorder quantity. |
| `batch_number` | `varchar(100)` | Yes | — | `—` | Batch number. |
| `serial_number` | `varchar(100)` | Yes | — | `—` | Serial number. |
| `expiration_date` | `timestamp with time zone` | Yes | INDEX | `—` | Expiration date. |
| `active` | `boolean` | Yes | — | `true` | Whether this record is active. |
| `created_by_id` | `bigint` | Yes | — | `—` | Created by id. |
| `updated_by_id` | `bigint` | Yes | — | `—` | Updated by id. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |
| `deleted_at` | `timestamp with time zone` | Yes | INDEX | `—` | Soft deletion timestamp; NULL means active. |

## `product_variants` (ProductVariant)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `product_id` | `bigint` | No | FK -> products.id, INDEX | `—` | Product id. |
| `name` | `varchar(150)` | No | — | `—` | Name. |
| `sku` | `varchar(100)` | Yes | UNIQUE | `—` | Sku. |
| `barcode` | `varchar(100)` | Yes | UNIQUE | `—` | Barcode. |
| `size` | `varchar(50)` | Yes | — | `—` | Size. |
| `color` | `varchar(50)` | Yes | — | `—` | Color. |
| `model` | `varchar(50)` | Yes | — | `—` | Model. |
| `purchase_price` | `numeric(18,4)` | Yes | — | `—` | Purchase price. |
| `selling_price` | `numeric(18,4)` | Yes | — | `—` | Selling price. |
| `active` | `boolean` | Yes | — | `true` | Whether this record is active. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |

## `product_images` (ProductImage)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `product_id` | `bigint` | No | INDEX | `—` | Product id. |
| `url` | `varchar(500)` | No | — | `—` | Url. |
| `is_primary` | `boolean` | Yes | — | `—` | Is primary. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |

## `warehouses` (Warehouse)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `name` | `varchar(150)` | No | UNIQUE | `—` | Name. |
| `code` | `varchar(50)` | No | UNIQUE | `—` | Code. |
| `address` | `varchar(500)` | Yes | — | `—` | Address. |
| `city` | `varchar(100)` | Yes | — | `—` | City. |
| `country` | `varchar(100)` | Yes | — | `—` | Country. |
| `active` | `boolean` | Yes | — | `true` | Whether this record is active. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |
| `deleted_at` | `timestamp with time zone` | Yes | INDEX | `—` | Soft deletion timestamp; NULL means active. |

## `warehouse_locations` (WarehouseLocation)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `warehouse_id` | `bigint` | No | INDEX | `—` | Warehouse id. |
| `zone` | `varchar(100)` | Yes | — | `—` | Zone. |
| `aisle` | `varchar(100)` | Yes | — | `—` | Aisle. |
| `shelf` | `varchar(100)` | Yes | — | `—` | Shelf. |
| `bin` | `varchar(100)` | Yes | — | `—` | Bin. |
| `code` | `varchar(100)` | Yes | UNIQUE | `—` | Code. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |

## `warehouse_stocks` (WarehouseStock)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `warehouse_id` | `bigint` | No | UNIQUE, INDEX | `—` | Warehouse id. |
| `product_id` | `bigint` | No | UNIQUE, INDEX | `—` | Product id. |
| `variant_id` | `bigint` | Yes | UNIQUE | `—` | Variant id. |
| `quantity` | `numeric(18,4)` | No | — | `0` | Inventory or transaction quantity in product units. |
| `reserved` | `numeric(18,4)` | No | — | `0` | Quantity currently reserved from available stock. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |

## `stock_movements` (StockMovement)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `warehouse_id` | `bigint` | No | INDEX | `—` | Warehouse id. |
| `product_id` | `bigint` | No | INDEX | `—` | Product id. |
| `variant_id` | `bigint` | Yes | — | `—` | Variant id. |
| `type` | `varchar(30)` | No | INDEX | `—` | Type. |
| `quantity` | `numeric(18,4)` | No | — | `—` | Inventory or transaction quantity in product units. |
| `balance_before` | `numeric(18,4)` | No | — | `—` | Balance before. |
| `balance_after` | `numeric(18,4)` | No | — | `—` | Balance after. |
| `reference_type` | `varchar(50)` | Yes | — | `—` | Reference type. |
| `reference_id` | `bigint` | Yes | — | `—` | Reference id. |
| `reason` | `varchar(500)` | Yes | — | `—` | Reason. |
| `responsible_id` | `bigint` | Yes | INDEX | `—` | Responsible id. |
| `created_at` | `timestamp with time zone` | Yes | INDEX | `—` | Record creation timestamp. |

## `stock_adjustments` (StockAdjustment)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `warehouse_id` | `bigint` | No | INDEX | `—` | Warehouse id. |
| `product_id` | `bigint` | No | INDEX | `—` | Product id. |
| `expected_qty` | `numeric(18,4)` | Yes | — | `—` | Expected qty. |
| `actual_qty` | `numeric(18,4)` | Yes | — | `—` | Actual qty. |
| `difference` | `numeric(18,4)` | Yes | — | `—` | Difference. |
| `reason` | `varchar(500)` | Yes | — | `—` | Reason. |
| `responsible_id` | `bigint` | Yes | — | `—` | Responsible id. |
| `created_at` | `timestamp with time zone` | Yes | INDEX | `—` | Record creation timestamp. |

## `stock_reservations` (StockReservation)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `warehouse_id` | `bigint` | No | INDEX | `—` | Warehouse id. |
| `product_id` | `bigint` | No | INDEX | `—` | Product id. |
| `sales_order_id` | `bigint` | Yes | INDEX | `—` | Sales order id. |
| `quantity` | `numeric(18,4)` | No | — | `—` | Inventory or transaction quantity in product units. |
| `status` | `varchar(30)` | No | INDEX | `—` | Current workflow status. |
| `expires_at` | `timestamp with time zone` | Yes | — | `—` | Expires at. |
| `created_by_id` | `bigint` | Yes | — | `—` | Created by id. |
| `released_at` | `timestamp with time zone` | Yes | — | `—` | Released at. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |

## `stock_transfers` (StockTransfer)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `reference_number` | `varchar(100)` | No | UNIQUE | `—` | Unique business reference number. |
| `source_warehouse_id` | `bigint` | No | INDEX | `—` | Source warehouse id. |
| `destination_warehouse_id` | `bigint` | No | INDEX | `—` | Destination warehouse id. |
| `status` | `varchar(30)` | No | INDEX | `—` | Current workflow status. |
| `notes` | `text` | Yes | — | `—` | Notes. |
| `requested_by_id` | `bigint` | Yes | — | `—` | Requested by id. |
| `approved_by_id` | `bigint` | Yes | — | `—` | Approved by id. |
| `completed_by_id` | `bigint` | Yes | — | `—` | Completed by id. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |

## `stock_transfer_items` (StockTransferItem)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `transfer_id` | `bigint` | No | INDEX | `—` | Transfer id. |
| `product_id` | `bigint` | No | INDEX | `—` | Product id. |
| `variant_id` | `bigint` | Yes | — | `—` | Variant id. |
| `quantity` | `numeric(18,4)` | No | — | `—` | Inventory or transaction quantity in product units. |

## `suppliers` (Supplier)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `name` | `varchar(200)` | No | INDEX | `—` | Name. |
| `email` | `varchar(255)` | Yes | — | `—` | Email. |
| `phone` | `varchar(50)` | Yes | — | `—` | Phone. |
| `address` | `text` | Yes | — | `—` | Address. |
| `tax_number` | `varchar(100)` | Yes | — | `—` | Tax number. |
| `payment_terms` | `varchar(255)` | Yes | — | `—` | Payment terms. |
| `bank_details` | `text` | Yes | — | `—` | Bank details. |
| `balance` | `numeric(18,4)` | Yes | — | `0` | Balance. |
| `active` | `boolean` | Yes | — | `true` | Whether this record is active. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |
| `deleted_at` | `timestamp with time zone` | Yes | INDEX | `—` | Soft deletion timestamp; NULL means active. |

## `customers` (Customer)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `name` | `varchar(200)` | No | INDEX | `—` | Name. |
| `email` | `varchar(255)` | Yes | — | `—` | Email. |
| `phone` | `varchar(50)` | Yes | — | `—` | Phone. |
| `address` | `text` | Yes | — | `—` | Address. |
| `tax_number` | `varchar(100)` | Yes | — | `—` | Tax number. |
| `balance` | `numeric(18,4)` | Yes | — | `0` | Balance. |
| `active` | `boolean` | Yes | — | `true` | Whether this record is active. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |
| `deleted_at` | `timestamp with time zone` | Yes | INDEX | `—` | Soft deletion timestamp; NULL means active. |

## `purchase_orders` (PurchaseOrder)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `reference_number` | `varchar(100)` | No | UNIQUE | `—` | Unique business reference number. |
| `supplier_id` | `bigint` | No | INDEX | `—` | Supplier id. |
| `warehouse_id` | `bigint` | No | INDEX | `—` | Warehouse id. |
| `status` | `varchar(30)` | No | INDEX | `—` | Current workflow status. |
| `subtotal` | `numeric(18,4)` | No | — | `0` | Subtotal. |
| `discount` | `numeric(18,4)` | No | — | `0` | Discount. |
| `tax` | `numeric(18,4)` | No | — | `0` | Tax. |
| `additional_costs` | `numeric(18,4)` | No | — | `0` | Additional costs. |
| `total` | `numeric(18,4)` | No | — | `0` | Total. |
| `paid_amount` | `numeric(18,4)` | No | — | `0` | Paid amount. |
| `approved_by_id` | `bigint` | Yes | — | `—` | Approved by id. |
| `created_by_id` | `bigint` | Yes | — | `—` | Created by id. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |
| `deleted_at` | `timestamp with time zone` | Yes | INDEX | `—` | Soft deletion timestamp; NULL means active. |

## `purchase_items` (PurchaseItem)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `purchase_order_id` | `bigint` | No | FK -> purchase_orders.id, INDEX | `—` | Purchase order id. |
| `product_id` | `bigint` | No | INDEX | `—` | Product id. |
| `variant_id` | `bigint` | Yes | — | `—` | Variant id. |
| `quantity` | `numeric(18,4)` | No | — | `—` | Inventory or transaction quantity in product units. |
| `received_quantity` | `numeric(18,4)` | No | — | `0` | Received quantity. |
| `unit_cost` | `numeric(18,4)` | No | — | `—` | Unit cost. |
| `discount` | `numeric(18,4)` | No | — | `0` | Discount. |
| `tax` | `numeric(18,4)` | No | — | `0` | Tax. |
| `line_total` | `numeric(18,4)` | No | — | `—` | Line total. |

## `purchase_receipts` (PurchaseReceipt)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `purchase_order_id` | `bigint` | No | INDEX | `—` | Purchase order id. |
| `reference_number` | `varchar(100)` | No | UNIQUE | `—` | Unique business reference number. |
| `received_by_id` | `bigint` | Yes | — | `—` | Received by id. |
| `received_at` | `timestamp with time zone` | Yes | — | `—` | Received at. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |

## `purchase_receipt_items` (PurchaseReceiptItem)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `purchase_receipt_id` | `bigint` | No | FK -> purchase_receipts.id, INDEX | `—` | Purchase receipt id. |
| `purchase_item_id` | `bigint` | No | INDEX | `—` | Purchase item id. |
| `product_id` | `bigint` | No | INDEX | `—` | Product id. |
| `quantity` | `numeric(18,4)` | No | — | `—` | Inventory or transaction quantity in product units. |

## `purchase_returns` (PurchaseReturn)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `purchase_order_id` | `bigint` | No | INDEX | `—` | Purchase order id. |
| `reference_number` | `varchar(100)` | No | UNIQUE | `—` | Unique business reference number. |
| `status` | `varchar(30)` | No | — | `—` | Current workflow status. |
| `reason` | `text` | Yes | — | `—` | Reason. |
| `created_by_id` | `bigint` | Yes | — | `—` | Created by id. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |

## `purchase_return_items` (PurchaseReturnItem)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `purchase_return_id` | `bigint` | No | FK -> purchase_returns.id, INDEX | `—` | Purchase return id. |
| `product_id` | `bigint` | No | INDEX | `—` | Product id. |
| `quantity` | `numeric(18,4)` | No | — | `—` | Inventory or transaction quantity in product units. |

## `sales_orders` (SalesOrder)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `reference_number` | `varchar(100)` | No | UNIQUE | `—` | Unique business reference number. |
| `customer_id` | `bigint` | Yes | INDEX | `—` | Customer id. |
| `warehouse_id` | `bigint` | No | INDEX | `—` | Warehouse id. |
| `status` | `varchar(30)` | No | INDEX | `—` | Current workflow status. |
| `subtotal` | `numeric(18,4)` | No | — | `0` | Subtotal. |
| `discount` | `numeric(18,4)` | No | — | `0` | Discount. |
| `tax` | `numeric(18,4)` | No | — | `0` | Tax. |
| `total` | `numeric(18,4)` | No | — | `0` | Total. |
| `paid_amount` | `numeric(18,4)` | No | — | `0` | Paid amount. |
| `created_by_id` | `bigint` | Yes | — | `—` | Created by id. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |
| `deleted_at` | `timestamp with time zone` | Yes | INDEX | `—` | Soft deletion timestamp; NULL means active. |

## `sales_items` (SalesItem)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `sales_order_id` | `bigint` | No | FK -> sales_orders.id, INDEX | `—` | Sales order id. |
| `product_id` | `bigint` | No | INDEX | `—` | Product id. |
| `variant_id` | `bigint` | Yes | — | `—` | Variant id. |
| `quantity` | `numeric(18,4)` | No | — | `—` | Inventory or transaction quantity in product units. |
| `fulfilled_quantity` | `numeric(18,4)` | No | — | `0` | Fulfilled quantity. |
| `unit_price` | `numeric(18,4)` | No | — | `—` | Unit price. |
| `cost_price` | `numeric(18,4)` | No | — | `0` | Cost price. |
| `discount` | `numeric(18,4)` | No | — | `0` | Discount. |
| `tax` | `numeric(18,4)` | No | — | `0` | Tax. |
| `line_total` | `numeric(18,4)` | No | — | `—` | Line total. |

## `sales_returns` (SalesReturn)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `sales_order_id` | `bigint` | No | INDEX | `—` | Sales order id. |
| `reference_number` | `varchar(100)` | No | UNIQUE | `—` | Unique business reference number. |
| `status` | `varchar(30)` | No | — | `—` | Current workflow status. |
| `reason` | `text` | Yes | — | `—` | Reason. |
| `created_by_id` | `bigint` | Yes | — | `—` | Created by id. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |

## `sales_return_items` (SalesReturnItem)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `sales_return_id` | `bigint` | No | FK -> sales_returns.id, INDEX | `—` | Sales return id. |
| `product_id` | `bigint` | No | INDEX | `—` | Product id. |
| `quantity` | `numeric(18,4)` | No | — | `—` | Inventory or transaction quantity in product units. |
| `refund_amount` | `numeric(18,4)` | No | — | `—` | Refund amount. |

## `payments` (Payment)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `payment_reference` | `varchar(100)` | No | UNIQUE | `—` | Payment reference. |
| `transaction_type` | `varchar(30)` | No | INDEX | `—` | Transaction type. |
| `transaction_id` | `bigint` | No | INDEX | `—` | Transaction id. |
| `supplier_id` | `bigint` | Yes | INDEX | `—` | Supplier id. |
| `customer_id` | `bigint` | Yes | INDEX | `—` | Customer id. |
| `amount` | `numeric(18,4)` | No | — | `—` | Amount. |
| `method` | `varchar(50)` | No | — | `—` | Method. |
| `status` | `varchar(30)` | No | — | `—` | Current workflow status. |
| `recorded_by_id` | `bigint` | Yes | — | `—` | Recorded by id. |
| `paid_at` | `timestamp with time zone` | Yes | — | `—` | Paid at. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |

## `notifications` (Notification)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `user_id` | `bigint` | Yes | INDEX | `—` | User id. |
| `type` | `varchar(50)` | No | INDEX | `—` | Type. |
| `title` | `varchar(200)` | No | — | `—` | Title. |
| `message` | `text` | Yes | — | `—` | Message. |
| `read_at` | `timestamp with time zone` | Yes | — | `—` | Read at. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |

## `audit_logs` (AuditLog)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `user_id` | `bigint` | Yes | INDEX | `—` | User id. |
| `action` | `varchar(100)` | No | INDEX | `—` | Action. |
| `entity_type` | `varchar(100)` | No | INDEX | `—` | Entity type. |
| `entity_id` | `bigint` | Yes | INDEX | `—` | Entity id. |
| `old_value` | `text` | Yes | — | `—` | Old value. |
| `new_value` | `text` | Yes | — | `—` | New value. |
| `ip_address` | `varchar(64)` | Yes | — | `—` | Ip address. |
| `created_at` | `timestamp with time zone` | Yes | INDEX | `—` | Record creation timestamp. |

## `system_settings` (SystemSetting)

| Column | PostgreSQL type | Nullable | Key / constraints | Default | Description |
|---|---|---:|---|---|---|
| `id` | `bigint` | No | PK | `—` | Surrogate primary key. |
| `key` | `varchar(100)` | No | UNIQUE | `—` | Key. |
| `value` | `text` | No | — | `—` | Value. |
| `updated_by` | `bigint` | Yes | — | `—` | Updated by. |
| `created_at` | `timestamp with time zone` | Yes | — | `—` | Record creation timestamp. |
| `updated_at` | `timestamp with time zone` | Yes | — | `—` | Last record update timestamp. |
| `deleted_at` | `timestamp with time zone` | Yes | INDEX | `—` | Soft deletion timestamp; NULL means active. |

## Relationship notes

Database-enforced foreign keys are listed in the column tables above. The declared associations include category parent/child; product category, brand, unit, and variants; user/role and role/permission join rows; and order/receipt/return parent-to-item relationships.

Several fields such as `supplier_id`, `warehouse_id`, `product_id`, `responsible_id`, and polymorphic `transaction_id` are plain scalar columns without a corresponding GORM association in the current structs. They are intentionally documented as non-FK references, not as enforced relations.

Unique indexes using a shared index name are composite. In particular, `idx_stock` uniquely constrains the pair `(warehouse_id, product_id)`, while `idx_stock_variant` uniquely constrains `variant_id`. These constraints do not mean each indexed column is independently unique.

No one-to-one association is declared. `users` to `roles` is many-to-many through `user_roles`; `roles` to `permissions` has a join model (`role_permissions`). Other declared associations are one-to-many.
