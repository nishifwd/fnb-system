CREATE TABLE "migrations"(
  "id" integer primary key autoincrement not null,
  "migration" varchar not null,
  "batch" integer not null
);
CREATE TABLE "users"(
  "id" integer primary key autoincrement not null,
  "name" varchar not null,
  "email" varchar not null,
  "email_verified_at" datetime,
  "password" varchar not null,
  "remember_token" varchar,
  "created_at" datetime,
  "updated_at" datetime,
  "role" varchar not null default 'waiter'
);
CREATE UNIQUE INDEX "users_email_unique" on "users"("email");
CREATE TABLE "password_reset_tokens"(
  "email" varchar not null,
  "token" varchar not null,
  "created_at" datetime,
  primary key("email")
);
CREATE TABLE "cache"(
  "key" varchar not null,
  "value" text not null,
  "expiration" integer not null,
  primary key("key")
);
CREATE INDEX "cache_expiration_index" on "cache"("expiration");
CREATE TABLE "cache_locks"(
  "key" varchar not null,
  "owner" varchar not null,
  "expiration" integer not null,
  primary key("key")
);
CREATE INDEX "cache_locks_expiration_index" on "cache_locks"("expiration");
CREATE TABLE "jobs"(
  "id" integer primary key autoincrement not null,
  "queue" varchar not null,
  "payload" text not null,
  "attempts" integer not null,
  "reserved_at" integer,
  "available_at" integer not null,
  "created_at" integer not null
);
CREATE INDEX "jobs_queue_index" on "jobs"("queue");
CREATE TABLE "job_batches"(
  "id" varchar not null,
  "name" varchar not null,
  "total_jobs" integer not null,
  "pending_jobs" integer not null,
  "failed_jobs" integer not null,
  "failed_job_ids" text not null,
  "options" text,
  "cancelled_at" integer,
  "created_at" integer not null,
  "finished_at" integer,
  primary key("id")
);
CREATE TABLE "failed_jobs"(
  "id" integer primary key autoincrement not null,
  "uuid" varchar not null,
  "connection" varchar not null,
  "queue" varchar not null,
  "payload" text not null,
  "exception" text not null,
  "failed_at" datetime not null default CURRENT_TIMESTAMP
);
CREATE INDEX "failed_jobs_connection_queue_failed_at_index" on "failed_jobs"(
  "connection",
  "queue",
  "failed_at"
);
CREATE UNIQUE INDEX "failed_jobs_uuid_unique" on "failed_jobs"("uuid");
CREATE TABLE "business_profiles"(
  "id" integer primary key autoincrement not null,
  "name" varchar not null,
  "phone" varchar,
  "address" text,
  "currency" varchar not null default 'MYR',
  "created_at" datetime,
  "updated_at" datetime,
  "service_mode" varchar not null default 'both',
  "service_charge_rate" numeric not null default '0',
  "tax_rate" numeric not null default '0',
  "payment_qr_path" varchar,
  "brand_color" varchar not null default '#173e31',
  "logo_path" varchar,
  "timezone" varchar not null default 'Asia/Kuala_Lumpur',
  "opening_hours" text,
  "halal_status" varchar not null default 'not_stated',
  "halal_note" text,
  "about" text
);
CREATE TABLE "menu_categories"(
  "id" integer primary key autoincrement not null,
  "name" varchar not null,
  "sort_order" integer not null default '0',
  "is_active" tinyint(1) not null default '1',
  "created_at" datetime,
  "updated_at" datetime
);
CREATE UNIQUE INDEX "menu_categories_name_unique" on "menu_categories"("name");
CREATE TABLE "menu_items"(
  "id" integer primary key autoincrement not null,
  "menu_category_id" integer not null,
  "name" varchar not null,
  "description" text,
  "price" numeric not null,
  "is_available" tinyint(1) not null default '1',
  "sort_order" integer not null default '0',
  "created_at" datetime,
  "updated_at" datetime,
  "is_drink" tinyint(1) not null default '0',
  "drink_options" text,
  "image_path" varchar,
  foreign key("menu_category_id") references "menu_categories"("id") on delete restrict
);
CREATE INDEX "menu_items_menu_category_id_sort_order_index" on "menu_items"(
  "menu_category_id",
  "sort_order"
);
CREATE TABLE "floor_areas"(
  "id" integer primary key autoincrement not null,
  "name" varchar not null,
  "sort_order" integer not null default '0',
  "created_at" datetime,
  "updated_at" datetime,
  "position_x" numeric not null default '0',
  "position_y" numeric not null default '0',
  "width" numeric not null default '65',
  "height" numeric not null default '100'
);
CREATE UNIQUE INDEX "floor_areas_name_unique" on "floor_areas"("name");
CREATE TABLE "floor_layouts"(
  "id" integer primary key autoincrement not null,
  "entrance_side" varchar not null default 'bottom',
  "entrance_offset" numeric not null default '50',
  "created_at" datetime,
  "updated_at" datetime,
  "entrance_x" numeric not null default '50',
  "entrance_y" numeric not null default '100'
);
CREATE TABLE "order_items"(
  "id" integer primary key autoincrement not null,
  "order_id" integer not null,
  "menu_item_id" integer,
  "name" varchar not null,
  "unit_price" numeric not null,
  "quantity" integer not null,
  "line_total" numeric not null,
  "created_at" datetime,
  "updated_at" datetime,
  "preparation" text,
  "remark" text,
  "is_drink" tinyint(1) not null default '0',
  "status" varchar not null default 'placed',
  foreign key("order_id") references "orders"("id") on delete cascade,
  foreign key("menu_item_id") references "menu_items"("id") on delete set null
);
CREATE TABLE "table_visits"(
  "id" integer primary key autoincrement not null,
  "dining_table_id" integer not null,
  "closed_at" datetime,
  "created_at" datetime,
  "updated_at" datetime,
  foreign key("dining_table_id") references "dining_tables"("id") on delete restrict
);
CREATE INDEX "table_visits_dining_table_id_closed_at_index" on "table_visits"(
  "dining_table_id",
  "closed_at"
);
CREATE TABLE "dining_tables"(
  "id" integer primary key autoincrement not null,
  "label" varchar not null,
  "capacity" integer not null,
  "shape" varchar not null default('round'),
  "position_x" numeric not null default('0'),
  "position_y" numeric not null default('0'),
  "created_at" datetime,
  "updated_at" datetime,
  "floor_area_id" integer,
  "rotation" integer not null default('0'),
  "qr_token" varchar,
  "qr_enabled" tinyint(1) not null default('1'),
  "active_visit_id" integer,
  foreign key("floor_area_id") references floor_areas("id") on delete restrict on update no action,
  foreign key("active_visit_id") references "table_visits"("id") on delete set null
);
CREATE UNIQUE INDEX "dining_tables_label_unique" on "dining_tables"("label");
CREATE UNIQUE INDEX "dining_tables_qr_token_unique" on "dining_tables"(
  "qr_token"
);
CREATE TABLE "orders"(
  "id" integer primary key autoincrement not null,
  "dining_table_id" integer,
  "created_by" integer,
  "status" varchar not null default('placed'),
  "total" numeric not null,
  "note" text,
  "created_at" datetime,
  "updated_at" datetime,
  "order_type" varchar not null default('dine_in'),
  "pickup_name" varchar,
  "currency" varchar not null default('MYR'),
  "discount_amount" numeric not null default('0'),
  "service_charge_amount" numeric not null default('0'),
  "tax_amount" numeric not null default('0'),
  "grand_total" numeric,
  "receipt_service_charge_rate" numeric,
  "receipt_tax_rate" numeric,
  "payment_method" varchar,
  "paid_at" datetime,
  "receipt_business_name" varchar,
  "receipt_business_phone" varchar,
  "receipt_business_address" text,
  "receipt_currency" varchar,
  "receipt_destination" varchar,
  "payment_reference" varchar,
  "payment_verified_by" integer,
  "source" varchar not null default('staff'),
  "public_order_key" varchar,
  "table_visit_id" integer,
  foreign key("payment_verified_by") references users("id") on delete set null on update no action,
  foreign key("created_by") references users("id") on delete set null on update no action,
  foreign key("dining_table_id") references dining_tables("id") on delete restrict on update no action,
  foreign key("table_visit_id") references "table_visits"("id") on delete set null
);
CREATE INDEX "orders_paid_at_created_at_index" on "orders"(
  "paid_at",
  "created_at"
);
CREATE UNIQUE INDEX "orders_public_order_key_unique" on "orders"(
  "public_order_key"
);
CREATE INDEX "orders_status_created_at_index" on "orders"(
  "status",
  "created_at"
);
CREATE TABLE "faq_entries"(
  "id" integer primary key autoincrement not null,
  "question" varchar not null,
  "answer" text not null,
  "is_active" tinyint(1) not null default '1',
  "sort_order" integer not null default '0',
  "created_at" datetime,
  "updated_at" datetime
);
CREATE TABLE "reservations"(
  "id" integer primary key autoincrement not null,
  "reference" varchar not null,
  "customer_name" varchar not null,
  "phone" varchar not null,
  "party_size" integer not null,
  "starts_at" datetime not null,
  "ends_at" datetime not null,
  "dining_table_id" integer,
  "status" varchar not null default 'confirmed',
  "note" text,
  "source" varchar not null default 'staff',
  "created_at" datetime,
  "updated_at" datetime,
  foreign key("dining_table_id") references "dining_tables"("id") on delete set null
);
CREATE INDEX "reservations_starts_at_status_index" on "reservations"(
  "starts_at",
  "status"
);
CREATE UNIQUE INDEX "reservations_reference_unique" on "reservations"(
  "reference"
);
CREATE TABLE "knowledge_chunks"(
  "id" integer primary key autoincrement not null,
  "source_key" varchar not null,
  "source_type" varchar not null,
  "content" text not null,
  "content_hash" varchar not null,
  "embedding" text,
  "embedding_model" varchar,
  "created_at" datetime,
  "updated_at" datetime
);
CREATE UNIQUE INDEX "knowledge_chunks_source_key_unique" on "knowledge_chunks"(
  "source_key"
);
CREATE TABLE "chat_conversations"(
  "id" integer primary key autoincrement not null,
  "public_id" varchar not null,
  "dining_table_id" integer,
  "created_at" datetime,
  "updated_at" datetime,
  foreign key("dining_table_id") references "dining_tables"("id") on delete set null
);
CREATE UNIQUE INDEX "chat_conversations_public_id_unique" on "chat_conversations"(
  "public_id"
);
CREATE TABLE "chat_messages"(
  "id" integer primary key autoincrement not null,
  "chat_conversation_id" integer not null,
  "role" varchar not null,
  "content" text not null,
  "low_confidence" tinyint(1) not null default '0',
  "created_at" datetime,
  "updated_at" datetime,
  foreign key("chat_conversation_id") references "chat_conversations"("id") on delete cascade
);
CREATE INDEX "chat_messages_role_low_confidence_created_at_index" on "chat_messages"(
  "role",
  "low_confidence",
  "created_at"
);
CREATE TABLE "sessions"(
  "id" varchar not null,
  "user_id" integer null,
  "ip_address" varchar null,
  "user_agent" text null,
  "payload" text not null,
  "last_activity" datetime not null,
  primary key("id")
);
CREATE INDEX "sessions_user_id_index" on "sessions"("user_id");
CREATE INDEX "sessions_last_activity_index" on "sessions"("last_activity");

INSERT INTO migrations VALUES(1,'0001_01_01_000000_create_users_table',1);
INSERT INTO migrations VALUES(2,'0001_01_01_000001_create_cache_table',1);
INSERT INTO migrations VALUES(3,'0001_01_01_000002_create_jobs_table',1);
INSERT INTO migrations VALUES(4,'2026_10_11_114420_create_business_profiles_table',2);
INSERT INTO migrations VALUES(5,'2026_10_11_114421_create_menu_categories_table',2);
INSERT INTO migrations VALUES(6,'2026_10_11_114422_create_menu_items_table',2);
INSERT INTO migrations VALUES(7,'2026_10_11_114423_create_dining_tables_table',2);
INSERT INTO migrations VALUES(8,'2026_10_11_143145_create_floor_areas_table',3);
INSERT INTO migrations VALUES(9,'2026_10_11_143146_add_area_and_rotation_to_dining_tables_table',3);
INSERT INTO migrations VALUES(10,'2026_10_11_145832_add_bounds_to_floor_areas_table',4);
INSERT INTO migrations VALUES(11,'2026_10_11_145833_create_floor_layouts_table',4);
INSERT INTO migrations VALUES(12,'2026_10_11_154459_add_role_to_users_table',5);
INSERT INTO migrations VALUES(13,'2026_10_11_235625_create_orders_table',6);
INSERT INTO migrations VALUES(14,'2026_10_11_235626_create_order_items_table',6);
INSERT INTO migrations VALUES(15,'2026_10_12_001904_add_service_mode_to_business_profiles_table',7);
INSERT INTO migrations VALUES(16,'2026_10_12_001905_add_order_type_and_pickup_name_to_orders_table',7);
INSERT INTO migrations VALUES(17,'2026_10_12_002322_add_drink_options_to_menu_items_table',8);
INSERT INTO migrations VALUES(18,'2026_10_12_002323_add_preparation_and_remark_to_order_items_table',8);
INSERT INTO migrations VALUES(19,'2026_10_12_005043_add_drink_options_to_menu_items_table',9);
INSERT INTO migrations VALUES(20,'2026_10_12_012242_add_entrance_coordinates_to_floor_layouts_table',10);
INSERT INTO migrations VALUES(21,'2026_10_12_013916_add_billing_settings_to_business_profiles_table',11);
INSERT INTO migrations VALUES(22,'2026_10_12_013917_add_payment_details_to_orders_table',11);
INSERT INTO migrations VALUES(23,'2026_10_12_014958_add_payment_qr_path_to_business_profiles_table',12);
INSERT INTO migrations VALUES(24,'2026_10_12_014959_add_payment_reference_to_orders_table',12);
INSERT INTO migrations VALUES(25,'2026_10_12_090912_add_customer_qr_ordering_to_tables_and_orders',13);
INSERT INTO migrations VALUES(26,'2026_10_12_105036_add_branding_to_business_profiles_table',14);
INSERT INTO migrations VALUES(27,'2026_10_12_131506_add_image_path_to_menu_items_table',15);
INSERT INTO migrations VALUES(28,'2026_10_12_135735_create_table_visits_and_link_orders',16);
INSERT INTO migrations VALUES(29,'2026_10_12_141603_drop_access_code_from_table_visits_table',17);
INSERT INTO migrations VALUES(30,'2026_10_19_000000_add_station_progress_to_order_items',18);
INSERT INTO migrations VALUES(31,'2026_11_11_000000_add_assistant_details_to_business_profiles_table',19);
INSERT INTO migrations VALUES(32,'2026_11_11_000001_create_faq_entries_table',19);
INSERT INTO migrations VALUES(33,'2026_11_11_000002_create_reservations_table',19);
INSERT INTO migrations VALUES(34,'2026_11_11_000003_create_knowledge_and_chat_tables',19);
INSERT INTO migrations VALUES(35,'2026_12_10_000000_recreate_sessions_table',20);
