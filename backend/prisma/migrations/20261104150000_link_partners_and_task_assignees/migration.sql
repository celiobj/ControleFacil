ALTER TABLE "checklist_items"
ADD COLUMN "responsible_user_id" TEXT;

ALTER TABLE "regularization_tasks"
ADD COLUMN "responsible_user_id" TEXT;

ALTER TABLE "auctions"
ADD COLUMN "auctioneer_partner_id" TEXT,
ADD COLUMN "broker_partner_id" TEXT;

ALTER TABLE "sales"
ADD COLUMN "buyer_partner_id" TEXT;

ALTER TABLE "expenses"
ADD COLUMN "contractor_partner_id" TEXT;

ALTER TABLE "renovations"
ADD COLUMN "supplier_partner_id" TEXT;

UPDATE "auctions" AS auction
SET "auctioneer_partner_id" = partner."id"
FROM "partners" AS partner
WHERE partner."type" = 'LEILOEIRO'
  AND LOWER(BTRIM(partner."name")) = LOWER(BTRIM(auction."auctioneer"))
  AND (
    SELECT COUNT(*)
    FROM "partners" AS candidate
    WHERE candidate."type" = 'LEILOEIRO'
      AND LOWER(BTRIM(candidate."name")) = LOWER(BTRIM(auction."auctioneer"))
  ) = 1;

UPDATE "auctions" AS auction
SET "broker_partner_id" = partner."id"
FROM "partners" AS partner
WHERE partner."type" = 'CORRETOR'
  AND auction."broker" IS NOT NULL
  AND LOWER(BTRIM(partner."name")) = LOWER(BTRIM(auction."broker"))
  AND (
    SELECT COUNT(*)
    FROM "partners" AS candidate
    WHERE candidate."type" = 'CORRETOR'
      AND LOWER(BTRIM(candidate."name")) = LOWER(BTRIM(auction."broker"))
  ) = 1;

UPDATE "sales" AS sale
SET "buyer_partner_id" = partner."id"
FROM "partners" AS partner
WHERE partner."type" = 'COMPRADOR'
  AND LOWER(BTRIM(partner."name")) = LOWER(BTRIM(sale."buyer"))
  AND (
    SELECT COUNT(*)
    FROM "partners" AS candidate
    WHERE candidate."type" = 'COMPRADOR'
      AND LOWER(BTRIM(candidate."name")) = LOWER(BTRIM(sale."buyer"))
  ) = 1;

UPDATE "expenses" AS expense
SET "contractor_partner_id" = partner."id"
FROM "partners" AS partner
WHERE partner."type" = 'EMPREITEIRA'
  AND expense."contractor" IS NOT NULL
  AND LOWER(BTRIM(partner."name")) = LOWER(BTRIM(expense."contractor"))
  AND (
    SELECT COUNT(*)
    FROM "partners" AS candidate
    WHERE candidate."type" = 'EMPREITEIRA'
      AND LOWER(BTRIM(candidate."name")) = LOWER(BTRIM(expense."contractor"))
  ) = 1;

UPDATE "renovations" AS renovation
SET "supplier_partner_id" = partner."id"
FROM "partners" AS partner
WHERE partner."type" = 'EMPREITEIRA'
  AND renovation."supplier" IS NOT NULL
  AND LOWER(BTRIM(partner."name")) = LOWER(BTRIM(renovation."supplier"))
  AND (
    SELECT COUNT(*)
    FROM "partners" AS candidate
    WHERE candidate."type" = 'EMPREITEIRA'
      AND LOWER(BTRIM(candidate."name")) = LOWER(BTRIM(renovation."supplier"))
  ) = 1;

ALTER TABLE "checklist_items"
ADD CONSTRAINT "checklist_items_responsible_user_id_fkey"
FOREIGN KEY ("responsible_user_id") REFERENCES "users"("id")
ON DELETE SET NULL ON UPDATE CASCADE;

ALTER TABLE "regularization_tasks"
ADD CONSTRAINT "regularization_tasks_responsible_user_id_fkey"
FOREIGN KEY ("responsible_user_id") REFERENCES "users"("id")
ON DELETE SET NULL ON UPDATE CASCADE;

ALTER TABLE "auctions"
ADD CONSTRAINT "auctions_auctioneer_partner_id_fkey"
FOREIGN KEY ("auctioneer_partner_id") REFERENCES "partners"("id")
ON DELETE SET NULL ON UPDATE CASCADE,
ADD CONSTRAINT "auctions_broker_partner_id_fkey"
FOREIGN KEY ("broker_partner_id") REFERENCES "partners"("id")
ON DELETE SET NULL ON UPDATE CASCADE;

ALTER TABLE "sales"
ADD CONSTRAINT "sales_buyer_partner_id_fkey"
FOREIGN KEY ("buyer_partner_id") REFERENCES "partners"("id")
ON DELETE SET NULL ON UPDATE CASCADE;

ALTER TABLE "expenses"
ADD CONSTRAINT "expenses_contractor_partner_id_fkey"
FOREIGN KEY ("contractor_partner_id") REFERENCES "partners"("id")
ON DELETE SET NULL ON UPDATE CASCADE;

ALTER TABLE "renovations"
ADD CONSTRAINT "renovations_supplier_partner_id_fkey"
FOREIGN KEY ("supplier_partner_id") REFERENCES "partners"("id")
ON DELETE SET NULL ON UPDATE CASCADE;

CREATE INDEX "checklist_items_responsible_user_id_idx"
ON "checklist_items"("responsible_user_id");

CREATE INDEX "regularization_tasks_responsible_user_id_idx"
ON "regularization_tasks"("responsible_user_id");

CREATE INDEX "auctions_auctioneer_partner_id_idx"
ON "auctions"("auctioneer_partner_id");

CREATE INDEX "auctions_broker_partner_id_idx"
ON "auctions"("broker_partner_id");

CREATE INDEX "sales_buyer_partner_id_idx"
ON "sales"("buyer_partner_id");

CREATE INDEX "expenses_contractor_partner_id_idx"
ON "expenses"("contractor_partner_id");

CREATE INDEX "renovations_supplier_partner_id_idx"
ON "renovations"("supplier_partner_id");
