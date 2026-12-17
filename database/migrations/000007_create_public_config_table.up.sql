-- 000007_create_public_config_table.up.sql
-- Tabel konfigurasi publik & gateway WhatsApp (single row id = 1).

CREATE TABLE IF NOT EXISTS public_config (
    id                        INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    rental_qris_link          TEXT NOT NULL DEFAULT '',
    rental_qris_image_url     TEXT NOT NULL DEFAULT '',
    admin_whatsapp_number     VARCHAR(30) NOT NULL DEFAULT '',
    whatsapp_api_url          TEXT NOT NULL DEFAULT '',
    whatsapp_api_token        TEXT NOT NULL DEFAULT '',
    whatsapp_message_template TEXT NOT NULL DEFAULT ''
);
