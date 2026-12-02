DROP TABLE IF EXISTS "public"."url";
-- Table Definition
CREATE TABLE "public"."url" (
    "id" int8 NOT NULL,
    "short_code" varchar(10) NOT NULL,
    "original_url" text NOT NULL,
    "clicks" int8 NOT NULL DEFAULT 0,
    "created_at" timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY ("id")
);




-- Indices
CREATE UNIQUE INDEX url_short_code_key ON public.url USING btree (short_code);

