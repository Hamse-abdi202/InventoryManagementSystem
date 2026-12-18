-- Schema documented from models/*.go and infra/database.go AutoMigrate list.
-- GORM association constraints only are represented as foreign keys.
-- Plain ID-named columns without model associations are not FK constraints.
BEGIN;
CREATE TABLE IF NOT EXISTS "roles" (
    "id" bigserial NOT NULL,
    "name" varchar(50) NOT NULL,
    "description" varchar(255),
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "permissions" (
    "id" bigserial NOT NULL,
    "code" varchar(100) NOT NULL,
    "description" varchar(255),
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "role_permissions" (
    "role_id" bigint NOT NULL,
    "permission_id" bigint NOT NULL,
    FOREIGN KEY ("role_id") REFERENCES "roles"("id"),
    FOREIGN KEY ("permission_id") REFERENCES "permissions"("id"),
    PRIMARY KEY ("role_id", "permission_id")
);
CREATE TABLE IF NOT EXISTS "users" (
    "id" bigserial NOT NULL,
    "full_name" varchar(150) NOT NULL,
    "email_address" varchar(255) NOT NULL,
    "password" varchar(255) NOT NULL,
    "active" boolean DEFAULT true,
    "last_login_at" timestamp with time zone,
    "created_by_id" bigint,
    "updated_by_id" bigint,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "deleted_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "user_roles" (
    "user_id" bigint NOT NULL,
    "role_id" bigint NOT NULL,
    FOREIGN KEY ("user_id") REFERENCES "users"("id"),
    FOREIGN KEY ("role_id") REFERENCES "roles"("id"),
    PRIMARY KEY ("user_id", "role_id")
);
CREATE TABLE IF NOT EXISTS "refresh_tokens" (
    "id" bigserial NOT NULL,
    "user_id" bigint NOT NULL,
    "token_hash" varchar(64) NOT NULL,
    "expires_at" timestamp with time zone NOT NULL,
    "revoked_at" timestamp with time zone,
    "created_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "login_activities" (
    "id" bigserial NOT NULL,
    "user_id" bigint,
    "ip_address" varchar(64),
    "user_agent" varchar(500),
    "success" boolean,
    "created_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "password_resets" (
    "id" bigserial NOT NULL,
    "user_id" bigint,
    "token_hash" varchar(64),
    "expires_at" timestamp with time zone,
    "used_at" timestamp with time zone,
    "created_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "categories" (
    "id" bigserial NOT NULL,
    "name" varchar(150) NOT NULL,
    "description" text,
    "parent_id" bigint,
    "active" boolean DEFAULT true,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "deleted_at" timestamp with time zone,
    FOREIGN KEY ("parent_id") REFERENCES "categories"("id"),
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "brands" (
    "id" bigserial NOT NULL,
    "name" varchar(150) NOT NULL,
    "description" text,
    "active" boolean DEFAULT true,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "deleted_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "unit_of_measures" (
    "id" bigserial NOT NULL,
    "name" varchar(100) NOT NULL,
    "abbreviation" varchar(20) NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "products" (
    "id" bigserial NOT NULL,
    "sku" varchar(100) NOT NULL,
    "barcode" varchar(100),
    "name" varchar(200) NOT NULL,
    "description" text,
    "category_id" bigint,
    "brand_id" bigint,
    "unit_id" bigint NOT NULL,
    "purchase_price" numeric(18,4) NOT NULL,
    "selling_price" numeric(18,4) NOT NULL,
    "minimum_stock" numeric(18,4) DEFAULT 0,
    "maximum_stock" numeric(18,4) DEFAULT 0,
    "reorder_level" numeric(18,4) DEFAULT 0,
    "reorder_quantity" numeric(18,4) DEFAULT 0,
    "batch_number" varchar(100),
    "serial_number" varchar(100),
    "expiration_date" timestamp with time zone,
    "active" boolean DEFAULT true,
    "created_by_id" bigint,
    "updated_by_id" bigint,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "deleted_at" timestamp with time zone,
    FOREIGN KEY ("category_id") REFERENCES "categories"("id"),
    FOREIGN KEY ("brand_id") REFERENCES "brands"("id"),
    FOREIGN KEY ("unit_id") REFERENCES "unit_of_measures"("id"),
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "product_variants" (
    "id" bigserial NOT NULL,
    "product_id" bigint NOT NULL,
    "name" varchar(150) NOT NULL,
    "sku" varchar(100),
    "barcode" varchar(100),
    "size" varchar(50),
    "color" varchar(50),
    "model" varchar(50),
    "purchase_price" numeric(18,4),
    "selling_price" numeric(18,4),
    "active" boolean DEFAULT true,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    FOREIGN KEY ("product_id") REFERENCES "products"("id"),
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "product_images" (
    "id" bigserial NOT NULL,
    "product_id" bigint NOT NULL,
    "url" varchar(500) NOT NULL,
    "is_primary" boolean,
    "created_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "warehouses" (
    "id" bigserial NOT NULL,
    "name" varchar(150) NOT NULL,
    "code" varchar(50) NOT NULL,
    "address" varchar(500),
    "city" varchar(100),
    "country" varchar(100),
    "active" boolean DEFAULT true,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "deleted_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "warehouse_locations" (
    "id" bigserial NOT NULL,
    "warehouse_id" bigint NOT NULL,
    "zone" varchar(100),
    "aisle" varchar(100),
    "shelf" varchar(100),
    "bin" varchar(100),
    "code" varchar(100),
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "warehouse_stocks" (
    "id" bigserial NOT NULL,
    "warehouse_id" bigint NOT NULL,
    "product_id" bigint NOT NULL,
    "variant_id" bigint,
    "quantity" numeric(18,4) NOT NULL DEFAULT 0,
    "reserved" numeric(18,4) NOT NULL DEFAULT 0,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "stock_movements" (
    "id" bigserial NOT NULL,
    "warehouse_id" bigint NOT NULL,
    "product_id" bigint NOT NULL,
    "variant_id" bigint,
    "type" varchar(30) NOT NULL,
    "quantity" numeric(18,4) NOT NULL,
    "balance_before" numeric(18,4) NOT NULL,
    "balance_after" numeric(18,4) NOT NULL,
    "reference_type" varchar(50),
    "reference_id" bigint,
    "reason" varchar(500),
    "responsible_id" bigint,
    "created_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "stock_adjustments" (
    "id" bigserial NOT NULL,
    "warehouse_id" bigint NOT NULL,
    "product_id" bigint NOT NULL,
    "expected_qty" numeric(18,4),
    "actual_qty" numeric(18,4),
    "difference" numeric(18,4),
    "reason" varchar(500),
    "responsible_id" bigint,
    "created_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "stock_reservations" (
    "id" bigserial NOT NULL,
    "warehouse_id" bigint NOT NULL,
    "product_id" bigint NOT NULL,
    "sales_order_id" bigint,
    "quantity" numeric(18,4) NOT NULL,
    "status" varchar(30) NOT NULL,
    "expires_at" timestamp with time zone,
    "created_by_id" bigint,
    "released_at" timestamp with time zone,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "stock_transfers" (
    "id" bigserial NOT NULL,
    "reference_number" varchar(100) NOT NULL,
    "source_warehouse_id" bigint NOT NULL,
    "destination_warehouse_id" bigint NOT NULL,
    "status" varchar(30) NOT NULL,
    "notes" text,
    "requested_by_id" bigint,
    "approved_by_id" bigint,
    "completed_by_id" bigint,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "stock_transfer_items" (
    "id" bigserial NOT NULL,
    "transfer_id" bigint NOT NULL,
    "product_id" bigint NOT NULL,
    "variant_id" bigint,
    "quantity" numeric(18,4) NOT NULL,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "suppliers" (
    "id" bigserial NOT NULL,
    "name" varchar(200) NOT NULL,
    "email" varchar(255),
    "phone" varchar(50),
    "address" text,
    "tax_number" varchar(100),
    "payment_terms" varchar(255),
    "bank_details" text,
    "balance" numeric(18,4) DEFAULT 0,
    "active" boolean DEFAULT true,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "deleted_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "customers" (
    "id" bigserial NOT NULL,
    "name" varchar(200) NOT NULL,
    "email" varchar(255),
    "phone" varchar(50),
    "address" text,
    "tax_number" varchar(100),
    "balance" numeric(18,4) DEFAULT 0,
    "active" boolean DEFAULT true,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "deleted_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "purchase_orders" (
    "id" bigserial NOT NULL,
    "reference_number" varchar(100) NOT NULL,
    "supplier_id" bigint NOT NULL,
    "warehouse_id" bigint NOT NULL,
    "status" varchar(30) NOT NULL,
    "subtotal" numeric(18,4) NOT NULL DEFAULT 0,
    "discount" numeric(18,4) NOT NULL DEFAULT 0,
    "tax" numeric(18,4) NOT NULL DEFAULT 0,
    "additional_costs" numeric(18,4) NOT NULL DEFAULT 0,
    "total" numeric(18,4) NOT NULL DEFAULT 0,
    "paid_amount" numeric(18,4) NOT NULL DEFAULT 0,
    "approved_by_id" bigint,
    "created_by_id" bigint,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "deleted_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "purchase_items" (
    "id" bigserial NOT NULL,
    "purchase_order_id" bigint NOT NULL,
    "product_id" bigint NOT NULL,
    "variant_id" bigint,
    "quantity" numeric(18,4) NOT NULL,
    "received_quantity" numeric(18,4) NOT NULL DEFAULT 0,
    "unit_cost" numeric(18,4) NOT NULL,
    "discount" numeric(18,4) NOT NULL DEFAULT 0,
    "tax" numeric(18,4) NOT NULL DEFAULT 0,
    "line_total" numeric(18,4) NOT NULL,
    FOREIGN KEY ("purchase_order_id") REFERENCES "purchase_orders"("id"),
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "purchase_receipts" (
    "id" bigserial NOT NULL,
    "purchase_order_id" bigint NOT NULL,
    "reference_number" varchar(100) NOT NULL,
    "received_by_id" bigint,
    "received_at" timestamp with time zone,
    "created_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "purchase_receipt_items" (
    "id" bigserial NOT NULL,
    "purchase_receipt_id" bigint NOT NULL,
    "purchase_item_id" bigint NOT NULL,
    "product_id" bigint NOT NULL,
    "quantity" numeric(18,4) NOT NULL,
    FOREIGN KEY ("purchase_receipt_id") REFERENCES "purchase_receipts"("id"),
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "purchase_returns" (
    "id" bigserial NOT NULL,
    "purchase_order_id" bigint NOT NULL,
    "reference_number" varchar(100) NOT NULL,
    "status" varchar(30) NOT NULL,
    "reason" text,
    "created_by_id" bigint,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "purchase_return_items" (
    "id" bigserial NOT NULL,
    "purchase_return_id" bigint NOT NULL,
    "product_id" bigint NOT NULL,
    "quantity" numeric(18,4) NOT NULL,
    FOREIGN KEY ("purchase_return_id") REFERENCES "purchase_returns"("id"),
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "sales_orders" (
    "id" bigserial NOT NULL,
    "reference_number" varchar(100) NOT NULL,
    "customer_id" bigint,
    "warehouse_id" bigint NOT NULL,
    "status" varchar(30) NOT NULL,
    "subtotal" numeric(18,4) NOT NULL DEFAULT 0,
    "discount" numeric(18,4) NOT NULL DEFAULT 0,
    "tax" numeric(18,4) NOT NULL DEFAULT 0,
    "total" numeric(18,4) NOT NULL DEFAULT 0,
    "paid_amount" numeric(18,4) NOT NULL DEFAULT 0,
    "created_by_id" bigint,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "deleted_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "sales_items" (
    "id" bigserial NOT NULL,
    "sales_order_id" bigint NOT NULL,
    "product_id" bigint NOT NULL,
    "variant_id" bigint,
    "quantity" numeric(18,4) NOT NULL,
    "fulfilled_quantity" numeric(18,4) NOT NULL DEFAULT 0,
    "unit_price" numeric(18,4) NOT NULL,
    "cost_price" numeric(18,4) NOT NULL DEFAULT 0,
    "discount" numeric(18,4) NOT NULL DEFAULT 0,
    "tax" numeric(18,4) NOT NULL DEFAULT 0,
    "line_total" numeric(18,4) NOT NULL,
    FOREIGN KEY ("sales_order_id") REFERENCES "sales_orders"("id"),
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "sales_returns" (
    "id" bigserial NOT NULL,
    "sales_order_id" bigint NOT NULL,
    "reference_number" varchar(100) NOT NULL,
    "status" varchar(30) NOT NULL,
    "reason" text,
    "created_by_id" bigint,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "sales_return_items" (
    "id" bigserial NOT NULL,
    "sales_return_id" bigint NOT NULL,
    "product_id" bigint NOT NULL,
    "quantity" numeric(18,4) NOT NULL,
    "refund_amount" numeric(18,4) NOT NULL,
    FOREIGN KEY ("sales_return_id") REFERENCES "sales_returns"("id"),
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "payments" (
    "id" bigserial NOT NULL,
    "payment_reference" varchar(100) NOT NULL,
    "transaction_type" varchar(30) NOT NULL,
    "transaction_id" bigint NOT NULL,
    "supplier_id" bigint,
    "customer_id" bigint,
    "amount" numeric(18,4) NOT NULL,
    "method" varchar(50) NOT NULL,
    "status" varchar(30) NOT NULL,
    "recorded_by_id" bigint,
    "paid_at" timestamp with time zone,
    "created_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "notifications" (
    "id" bigserial NOT NULL,
    "user_id" bigint,
    "type" varchar(50) NOT NULL,
    "title" varchar(200) NOT NULL,
    "message" text,
    "read_at" timestamp with time zone,
    "created_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "audit_logs" (
    "id" bigserial NOT NULL,
    "user_id" bigint,
    "action" varchar(100) NOT NULL,
    "entity_type" varchar(100) NOT NULL,
    "entity_id" bigint,
    "old_value" text,
    "new_value" text,
    "ip_address" varchar(64),
    "created_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE TABLE IF NOT EXISTS "system_settings" (
    "id" bigserial NOT NULL,
    "key" varchar(100) NOT NULL,
    "value" text NOT NULL,
    "updated_by" bigint,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "deleted_at" timestamp with time zone,
    PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX IF NOT EXISTS "idx_roles_name" ON "roles" ("name");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_permissions_code" ON "permissions" ("code");
CREATE INDEX IF NOT EXISTS "idx_users_deleted_at" ON "users" ("deleted_at");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_users_email_address" ON "users" ("email_address");
CREATE INDEX IF NOT EXISTS "idx_refresh_tokens_user_id" ON "refresh_tokens" ("user_id");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_refresh_tokens_token_hash" ON "refresh_tokens" ("token_hash");
CREATE INDEX IF NOT EXISTS "idx_login_activities_user_id" ON "login_activities" ("user_id");
CREATE INDEX IF NOT EXISTS "idx_password_resets_user_id" ON "password_resets" ("user_id");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_password_resets_token_hash" ON "password_resets" ("token_hash");
CREATE INDEX IF NOT EXISTS "idx_categories_parent_id" ON "categories" ("parent_id");
CREATE INDEX IF NOT EXISTS "idx_categories_deleted_at" ON "categories" ("deleted_at");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_categories_name" ON "categories" ("name");
CREATE INDEX IF NOT EXISTS "idx_brands_deleted_at" ON "brands" ("deleted_at");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_brands_name" ON "brands" ("name");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_unit_of_measures_name" ON "unit_of_measures" ("name");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_unit_of_measures_abbreviation" ON "unit_of_measures" ("abbreviation");
CREATE INDEX IF NOT EXISTS "idx_products_name" ON "products" ("name");
CREATE INDEX IF NOT EXISTS "idx_products_category_id" ON "products" ("category_id");
CREATE INDEX IF NOT EXISTS "idx_products_brand_id" ON "products" ("brand_id");
CREATE INDEX IF NOT EXISTS "idx_products_expiration_date" ON "products" ("expiration_date");
CREATE INDEX IF NOT EXISTS "idx_products_deleted_at" ON "products" ("deleted_at");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_products_sku" ON "products" ("sku");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_products_barcode" ON "products" ("barcode");
CREATE INDEX IF NOT EXISTS "idx_product_variants_product_id" ON "product_variants" ("product_id");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_product_variants_sku" ON "product_variants" ("sku");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_product_variants_barcode" ON "product_variants" ("barcode");
CREATE INDEX IF NOT EXISTS "idx_product_images_product_id" ON "product_images" ("product_id");
CREATE INDEX IF NOT EXISTS "idx_warehouses_deleted_at" ON "warehouses" ("deleted_at");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_warehouses_name" ON "warehouses" ("name");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_warehouses_code" ON "warehouses" ("code");
CREATE INDEX IF NOT EXISTS "idx_warehouse_locations_warehouse_id" ON "warehouse_locations" ("warehouse_id");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_warehouse_locations_code" ON "warehouse_locations" ("code");
CREATE INDEX IF NOT EXISTS "idx_warehouse_stocks_warehouse_id" ON "warehouse_stocks" ("warehouse_id");
CREATE INDEX IF NOT EXISTS "idx_warehouse_stocks_product_id" ON "warehouse_stocks" ("product_id");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_stock" ON "warehouse_stocks" ("warehouse_id", "product_id");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_stock_variant" ON "warehouse_stocks" ("variant_id");
CREATE INDEX IF NOT EXISTS "idx_stock_movements_warehouse_id" ON "stock_movements" ("warehouse_id");
CREATE INDEX IF NOT EXISTS "idx_stock_movements_product_id" ON "stock_movements" ("product_id");
CREATE INDEX IF NOT EXISTS "idx_stock_movements_type" ON "stock_movements" ("type");
CREATE INDEX IF NOT EXISTS "idx_stock_movements_responsible_id" ON "stock_movements" ("responsible_id");
CREATE INDEX IF NOT EXISTS "idx_stock_movements_created_at" ON "stock_movements" ("created_at");
CREATE INDEX IF NOT EXISTS "idx_stock_adjustments_warehouse_id" ON "stock_adjustments" ("warehouse_id");
CREATE INDEX IF NOT EXISTS "idx_stock_adjustments_product_id" ON "stock_adjustments" ("product_id");
CREATE INDEX IF NOT EXISTS "idx_stock_adjustments_created_at" ON "stock_adjustments" ("created_at");
CREATE INDEX IF NOT EXISTS "idx_stock_reservations_warehouse_id" ON "stock_reservations" ("warehouse_id");
CREATE INDEX IF NOT EXISTS "idx_stock_reservations_product_id" ON "stock_reservations" ("product_id");
CREATE INDEX IF NOT EXISTS "idx_stock_reservations_sales_order_id" ON "stock_reservations" ("sales_order_id");
CREATE INDEX IF NOT EXISTS "idx_stock_reservations_status" ON "stock_reservations" ("status");
CREATE INDEX IF NOT EXISTS "idx_stock_transfers_source_warehouse_id" ON "stock_transfers" ("source_warehouse_id");
CREATE INDEX IF NOT EXISTS "idx_stock_transfers_destination_warehouse_id" ON "stock_transfers" ("destination_warehouse_id");
CREATE INDEX IF NOT EXISTS "idx_stock_transfers_status" ON "stock_transfers" ("status");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_stock_transfers_reference_number" ON "stock_transfers" ("reference_number");
CREATE INDEX IF NOT EXISTS "idx_stock_transfer_items_transfer_id" ON "stock_transfer_items" ("transfer_id");
CREATE INDEX IF NOT EXISTS "idx_stock_transfer_items_product_id" ON "stock_transfer_items" ("product_id");
CREATE INDEX IF NOT EXISTS "idx_suppliers_name" ON "suppliers" ("name");
CREATE INDEX IF NOT EXISTS "idx_suppliers_deleted_at" ON "suppliers" ("deleted_at");
CREATE INDEX IF NOT EXISTS "idx_customers_name" ON "customers" ("name");
CREATE INDEX IF NOT EXISTS "idx_customers_deleted_at" ON "customers" ("deleted_at");
CREATE INDEX IF NOT EXISTS "idx_purchase_orders_supplier_id" ON "purchase_orders" ("supplier_id");
CREATE INDEX IF NOT EXISTS "idx_purchase_orders_warehouse_id" ON "purchase_orders" ("warehouse_id");
CREATE INDEX IF NOT EXISTS "idx_purchase_orders_status" ON "purchase_orders" ("status");
CREATE INDEX IF NOT EXISTS "idx_purchase_orders_deleted_at" ON "purchase_orders" ("deleted_at");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_purchase_orders_reference_number" ON "purchase_orders" ("reference_number");
CREATE INDEX IF NOT EXISTS "idx_purchase_items_purchase_order_id" ON "purchase_items" ("purchase_order_id");
CREATE INDEX IF NOT EXISTS "idx_purchase_items_product_id" ON "purchase_items" ("product_id");
CREATE INDEX IF NOT EXISTS "idx_purchase_receipts_purchase_order_id" ON "purchase_receipts" ("purchase_order_id");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_purchase_receipts_reference_number" ON "purchase_receipts" ("reference_number");
CREATE INDEX IF NOT EXISTS "idx_purchase_receipt_items_purchase_receipt_id" ON "purchase_receipt_items" ("purchase_receipt_id");
CREATE INDEX IF NOT EXISTS "idx_purchase_receipt_items_purchase_item_id" ON "purchase_receipt_items" ("purchase_item_id");
CREATE INDEX IF NOT EXISTS "idx_purchase_receipt_items_product_id" ON "purchase_receipt_items" ("product_id");
CREATE INDEX IF NOT EXISTS "idx_purchase_returns_purchase_order_id" ON "purchase_returns" ("purchase_order_id");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_purchase_returns_reference_number" ON "purchase_returns" ("reference_number");
CREATE INDEX IF NOT EXISTS "idx_purchase_return_items_purchase_return_id" ON "purchase_return_items" ("purchase_return_id");
CREATE INDEX IF NOT EXISTS "idx_purchase_return_items_product_id" ON "purchase_return_items" ("product_id");
CREATE INDEX IF NOT EXISTS "idx_sales_orders_customer_id" ON "sales_orders" ("customer_id");
CREATE INDEX IF NOT EXISTS "idx_sales_orders_warehouse_id" ON "sales_orders" ("warehouse_id");
CREATE INDEX IF NOT EXISTS "idx_sales_orders_status" ON "sales_orders" ("status");
CREATE INDEX IF NOT EXISTS "idx_sales_orders_deleted_at" ON "sales_orders" ("deleted_at");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_sales_orders_reference_number" ON "sales_orders" ("reference_number");
CREATE INDEX IF NOT EXISTS "idx_sales_items_sales_order_id" ON "sales_items" ("sales_order_id");
CREATE INDEX IF NOT EXISTS "idx_sales_items_product_id" ON "sales_items" ("product_id");
CREATE INDEX IF NOT EXISTS "idx_sales_returns_sales_order_id" ON "sales_returns" ("sales_order_id");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_sales_returns_reference_number" ON "sales_returns" ("reference_number");
CREATE INDEX IF NOT EXISTS "idx_sales_return_items_sales_return_id" ON "sales_return_items" ("sales_return_id");
CREATE INDEX IF NOT EXISTS "idx_sales_return_items_product_id" ON "sales_return_items" ("product_id");
CREATE INDEX IF NOT EXISTS "idx_payments_transaction_type" ON "payments" ("transaction_type");
CREATE INDEX IF NOT EXISTS "idx_payments_transaction_id" ON "payments" ("transaction_id");
CREATE INDEX IF NOT EXISTS "idx_payments_supplier_id" ON "payments" ("supplier_id");
CREATE INDEX IF NOT EXISTS "idx_payments_customer_id" ON "payments" ("customer_id");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_payments_payment_reference" ON "payments" ("payment_reference");
CREATE INDEX IF NOT EXISTS "idx_notifications_user_id" ON "notifications" ("user_id");
CREATE INDEX IF NOT EXISTS "idx_notifications_type" ON "notifications" ("type");
CREATE INDEX IF NOT EXISTS "idx_audit_logs_user_id" ON "audit_logs" ("user_id");
CREATE INDEX IF NOT EXISTS "idx_audit_logs_action" ON "audit_logs" ("action");
CREATE INDEX IF NOT EXISTS "idx_audit_logs_entity_type" ON "audit_logs" ("entity_type");
CREATE INDEX IF NOT EXISTS "idx_audit_logs_entity_id" ON "audit_logs" ("entity_id");
CREATE INDEX IF NOT EXISTS "idx_audit_logs_created_at" ON "audit_logs" ("created_at");
CREATE INDEX IF NOT EXISTS "idx_system_settings_deleted_at" ON "system_settings" ("deleted_at");
CREATE UNIQUE INDEX IF NOT EXISTS "idx_system_settings_key" ON "system_settings" ("key");
COMMIT;
