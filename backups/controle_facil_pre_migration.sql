--
-- PostgreSQL database dump
--

\restrict Fuba8bTwkVgcFcDoZgVLptMp6ANISE1WOg9T75f8aSdmZP0L3nGIpZQs8ygsqSo

-- Dumped from database version 18.4
-- Dumped by pg_dump version 18.4

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: AcquisitionPaymentMethod; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."AcquisitionPaymentMethod" AS ENUM (
    'OWN_RESOURCES',
    'FGTS',
    'FINANCING',
    'FGTS_AND_OWN_RESOURCES',
    'FINANCING_AND_OWN_RESOURCES',
    'FGTS_AND_FINANCING',
    'MIXED',
    'OTHER'
);


ALTER TYPE public."AcquisitionPaymentMethod" OWNER TO postgres;

--
-- Name: AcquisitionSource; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."AcquisitionSource" AS ENUM (
    'AUCTION',
    'DIRECT',
    'PREFERENCE',
    'ONLINE',
    'OTHER'
);


ALTER TYPE public."AcquisitionSource" OWNER TO postgres;

--
-- Name: AcquisitionStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."AcquisitionStatus" AS ENUM (
    'PLANNED',
    'COMPLETED',
    'CANCELLED'
);


ALTER TYPE public."AcquisitionStatus" OWNER TO postgres;

--
-- Name: ChecklistItemStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."ChecklistItemStatus" AS ENUM (
    'PENDENTE',
    'EM_ANDAMENTO',
    'CONCLUIDO',
    'NAO_APLICAVEL'
);


ALTER TYPE public."ChecklistItemStatus" OWNER TO postgres;

--
-- Name: ExpenseCategory; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."ExpenseCategory" AS ENUM (
    'ITBI',
    'CARTORIO',
    'ADVOGADO',
    'CONDOMINIO',
    'IPTU',
    'REFORMA',
    'LIMPEZA',
    'ENERGIA',
    'AGUA',
    'FINANCIAMENTO',
    'TAXAS',
    'OUTROS'
);


ALTER TYPE public."ExpenseCategory" OWNER TO postgres;

--
-- Name: ExpenseStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."ExpenseStatus" AS ENUM (
    'PENDENTE',
    'EFETIVADA'
);


ALTER TYPE public."ExpenseStatus" OWNER TO postgres;

--
-- Name: FinancialCostCategory; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."FinancialCostCategory" AS ENUM (
    'ACQUISITION',
    'REGULARIZATION',
    'POSSESSION',
    'RENOVATION',
    'OPERATIONAL',
    'FINANCING',
    'SALE',
    'OTHER'
);


ALTER TYPE public."FinancialCostCategory" OWNER TO postgres;

--
-- Name: OccupationStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."OccupationStatus" AS ENUM (
    'UNKNOWN',
    'VACANT',
    'OCCUPIED',
    'FORMER_OWNER',
    'TENANT',
    'THIRD_PARTY',
    'DISPUTED'
);


ALTER TYPE public."OccupationStatus" OWNER TO postgres;

--
-- Name: PartnerType; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."PartnerType" AS ENUM (
    'LEILOEIRO',
    'CORRETOR',
    'EMPREITEIRA',
    'COMPRADOR'
);


ALTER TYPE public."PartnerType" OWNER TO postgres;

--
-- Name: PossessionStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."PossessionStatus" AS ENUM (
    'NOT_TAKEN',
    'PENDING',
    'TAKEN',
    'DISPUTED',
    'VACANT'
);


ALTER TYPE public."PossessionStatus" OWNER TO postgres;

--
-- Name: PropertyDocumentStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."PropertyDocumentStatus" AS ENUM (
    'PENDING',
    'VALID',
    'EXPIRED',
    'REJECTED',
    'RECEIVED',
    'VALIDATED',
    'CANCELLED',
    'PENDENTE',
    'RECEBIDO',
    'VALIDADO',
    'VENCIDO',
    'CANCELADO'
);


ALTER TYPE public."PropertyDocumentStatus" OWNER TO postgres;

--
-- Name: PropertyDocumentType; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."PropertyDocumentType" AS ENUM (
    'REGISTRY',
    'AUCTION_NOTICE',
    'PURCHASE_CONTRACT',
    'TAX',
    'CERTIFICATE',
    'PHOTO',
    'OTHER',
    'EDITAL',
    'ANUNCIO_CAIXA',
    'MATRICULA',
    'CERTIDAO_MATRICULA',
    'TERMO_ARREMATACAO',
    'COMPROVANTE_PAGAMENTO',
    'COMPROVANTE_FGTS',
    'CONTRATO_CAIXA',
    'ITBI',
    'COMPROVANTE_ITBI',
    'PROTOCOLO_CARTORIO',
    'REGISTRO_IMOVEL',
    'MATRICULA_ATUALIZADA',
    'IPTU',
    'CONDOMINIO',
    'VISTORIA',
    'ORCAMENTO',
    'NOTA_FISCAL',
    'FOTO',
    'CONTRATO_VENDA',
    'OUTRO'
);


ALTER TYPE public."PropertyDocumentType" OWNER TO postgres;

--
-- Name: PropertyEventType; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."PropertyEventType" AS ENUM (
    'NOTE',
    'STATUS_CHANGE',
    'DOCUMENT',
    'POSSESSION',
    'REGULARIZATION',
    'EXPENSE',
    'SALE',
    'OTHER',
    'ANALISE',
    'LANCE',
    'ARREMATACAO',
    'PAGAMENTO',
    'FGTS',
    'FINANCIAMENTO',
    'ITBI',
    'CARTORIO',
    'REFORMA',
    'DOCUMENTO',
    'REGULARIZACAO',
    'POSSE',
    'DESPESA',
    'VENDA',
    'OUTRO'
);


ALTER TYPE public."PropertyEventType" OWNER TO postgres;

--
-- Name: PropertyNegotiationType; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."PropertyNegotiationType" AS ENUM (
    'LEILAO_SFI',
    'EXERCICIO_DIREITO_PREFERENCIA',
    'LICITACAO_ABERTA',
    'VENDA_ONLINE',
    'COMPRA_DIRETA'
);


ALTER TYPE public."PropertyNegotiationType" OWNER TO postgres;

--
-- Name: PropertyStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."PropertyStatus" AS ENUM (
    'EM_ANALISE',
    'ARREMATADO',
    'REGULARIZACAO',
    'REFORMA',
    'PRONTO_PARA_VENDA',
    'VENDIDO',
    'CANCELADO'
);


ALTER TYPE public."PropertyStatus" OWNER TO postgres;

--
-- Name: PropertyType; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."PropertyType" AS ENUM (
    'CASA',
    'APARTAMENTO',
    'TERRENO',
    'COMERCIAL',
    'RURAL',
    'OUTRO'
);


ALTER TYPE public."PropertyType" OWNER TO postgres;

--
-- Name: RegularizationStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."RegularizationStatus" AS ENUM (
    'NOT_STARTED',
    'IN_PROGRESS',
    'COMPLETED',
    'BLOCKED',
    'PENDENTE',
    'EM_ANDAMENTO',
    'CONCLUIDA',
    'BLOQUEADA'
);


ALTER TYPE public."RegularizationStatus" OWNER TO postgres;

--
-- Name: RegularizationTaskCategory; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."RegularizationTaskCategory" AS ENUM (
    'CAIXA',
    'CARTORIO',
    'PREFEITURA',
    'ITBI',
    'CONDOMINIO',
    'DOCUMENTACAO',
    'JURIDICO',
    'OUTROS'
);


ALTER TYPE public."RegularizationTaskCategory" OWNER TO postgres;

--
-- Name: RegularizationTaskStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."RegularizationTaskStatus" AS ENUM (
    'PENDING',
    'IN_PROGRESS',
    'COMPLETED',
    'BLOCKED',
    'CANCELLED'
);


ALTER TYPE public."RegularizationTaskStatus" OWNER TO postgres;

--
-- Name: RenovationStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."RenovationStatus" AS ENUM (
    'PLANEJADA',
    'EM_ANDAMENTO',
    'CONCLUIDA'
);


ALTER TYPE public."RenovationStatus" OWNER TO postgres;

--
-- Name: Role; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."Role" AS ENUM (
    'ADMIN',
    'INVESTIDOR',
    'CONSULTA'
);


ALTER TYPE public."Role" OWNER TO postgres;

--
-- Name: SaleScenarioStatus; Type: TYPE; Schema: public; Owner: postgres
--

CREATE TYPE public."SaleScenarioStatus" AS ENUM (
    'DRAFT',
    'ACTIVE',
    'SELECTED',
    'ARCHIVED'
);


ALTER TYPE public."SaleScenarioStatus" OWNER TO postgres;

--
-- Name: touch_property_activity(); Type: FUNCTION; Schema: public; Owner: postgres
--

CREATE FUNCTION public.touch_property_activity() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
  affected_property_id text;
  activity_timestamp timestamp(3) without time zone;
BEGIN
  activity_timestamp := CURRENT_TIMESTAMP AT TIME ZONE 'UTC';

  IF TG_TABLE_NAME = 'checklist_items' THEN
    IF TG_OP <> 'INSERT' THEN
      SELECT property_id INTO affected_property_id
      FROM property_checklists
      WHERE id = OLD.checklist_id;
      UPDATE properties SET updated_at = activity_timestamp
      WHERE id = affected_property_id;
    END IF;
    IF TG_OP <> 'DELETE' THEN
      SELECT property_id INTO affected_property_id
      FROM property_checklists
      WHERE id = NEW.checklist_id;
      UPDATE properties SET updated_at = activity_timestamp
      WHERE id = affected_property_id;
    END IF;
  ELSIF TG_TABLE_NAME = 'regularization_tasks' THEN
    IF TG_OP <> 'INSERT' THEN
      SELECT property_id INTO affected_property_id
      FROM property_regularizations
      WHERE id = OLD.regularization_id;
      UPDATE properties SET updated_at = activity_timestamp
      WHERE id = affected_property_id;
    END IF;
    IF TG_OP <> 'DELETE' THEN
      SELECT property_id INTO affected_property_id
      FROM property_regularizations
      WHERE id = NEW.regularization_id;
      UPDATE properties SET updated_at = activity_timestamp
      WHERE id = affected_property_id;
    END IF;
  ELSE
    IF TG_OP <> 'INSERT' THEN
      UPDATE properties SET updated_at = activity_timestamp
      WHERE id = OLD.property_id;
    END IF;
    IF TG_OP <> 'DELETE' THEN
      UPDATE properties SET updated_at = activity_timestamp
      WHERE id = NEW.property_id;
    END IF;
  END IF;

  RETURN NULL;
END;
$$;


ALTER FUNCTION public.touch_property_activity() OWNER TO postgres;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: _prisma_migrations; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public._prisma_migrations (
    id character varying(36) NOT NULL,
    checksum character varying(64) NOT NULL,
    finished_at timestamp with time zone,
    migration_name character varying(255) NOT NULL,
    logs text,
    rolled_back_at timestamp with time zone,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    applied_steps_count integer DEFAULT 0 NOT NULL
);


ALTER TABLE public._prisma_migrations OWNER TO postgres;

--
-- Name: acquisitions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.acquisitions (
    id text NOT NULL,
    property_id text NOT NULL,
    purchase_price numeric(14,2),
    purchase_date timestamp(3) without time zone,
    status public."AcquisitionStatus" DEFAULT 'PLANNED'::public."AcquisitionStatus" NOT NULL,
    source public."AcquisitionSource" DEFAULT 'AUCTION'::public."AcquisitionSource" NOT NULL,
    notes text,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) without time zone NOT NULL,
    auctioneer_commission numeric(14,2),
    own_resources_amount numeric(14,2),
    fgts_amount numeric(14,2),
    financing_amount numeric(14,2),
    other_resources_amount numeric(14,2),
    acquisition_date timestamp(3) without time zone,
    payment_date timestamp(3) without time zone,
    payment_method public."AcquisitionPaymentMethod"
);


ALTER TABLE public.acquisitions OWNER TO postgres;

--
-- Name: auctions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.auctions (
    id text NOT NULL,
    property_id text NOT NULL,
    auctioneer text NOT NULL,
    portal text,
    process_number text,
    appraisal_value numeric(14,2),
    minimum_value numeric(14,2),
    auction_value numeric(14,2) NOT NULL,
    auction_date timestamp(3) without time zone NOT NULL,
    acquisition_date timestamp(3) without time zone,
    notes text,
    broker text
);


ALTER TABLE public.auctions OWNER TO postgres;

--
-- Name: checklist_items; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.checklist_items (
    id text NOT NULL,
    checklist_id text NOT NULL,
    category text NOT NULL,
    title text NOT NULL,
    description text,
    status public."ChecklistItemStatus" DEFAULT 'PENDENTE'::public."ChecklistItemStatus" NOT NULL,
    responsible text,
    due_date timestamp(3) without time zone,
    completed_at timestamp(3) without time zone,
    notes text,
    sort_order integer DEFAULT 0 NOT NULL,
    phase text DEFAULT 'ANTES DO LANCE'::text NOT NULL,
    stage text DEFAULT ''::text NOT NULL,
    task text DEFAULT ''::text NOT NULL
);


ALTER TABLE public.checklist_items OWNER TO postgres;

--
-- Name: expenses; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.expenses (
    id text NOT NULL,
    property_id text NOT NULL,
    category public."ExpenseCategory" NOT NULL,
    description text NOT NULL,
    amount numeric(14,2) NOT NULL,
    date timestamp(3) without time zone NOT NULL,
    receipt_path text,
    notes text,
    contractor text,
    financial_category public."FinancialCostCategory",
    renovation_id text,
    status public."ExpenseStatus" DEFAULT 'EFETIVADA'::public."ExpenseStatus" NOT NULL
);


ALTER TABLE public.expenses OWNER TO postgres;

--
-- Name: partners; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.partners (
    id text NOT NULL,
    type public."PartnerType" NOT NULL,
    name text NOT NULL,
    document character varying(18),
    email text,
    phone character varying(30),
    company character varying(120),
    notes text,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) without time zone NOT NULL
);


ALTER TABLE public.partners OWNER TO postgres;

--
-- Name: properties; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.properties (
    id text NOT NULL,
    code text NOT NULL,
    title text NOT NULL,
    type public."PropertyType" NOT NULL,
    address text NOT NULL,
    number text,
    complement text,
    neighborhood text NOT NULL,
    city text NOT NULL,
    state text NOT NULL,
    zip_code text,
    total_area numeric(12,2),
    built_area numeric(12,2),
    registry_number text,
    description text,
    status public."PropertyStatus" DEFAULT 'EM_ANALISE'::public."PropertyStatus" NOT NULL,
    notes text,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) without time zone NOT NULL,
    negotiation_type public."PropertyNegotiationType",
    negotiation_deadline date
);


ALTER TABLE public.properties OWNER TO postgres;

--
-- Name: property_checklists; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.property_checklists (
    id text NOT NULL,
    property_id text NOT NULL,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) without time zone NOT NULL
);


ALTER TABLE public.property_checklists OWNER TO postgres;

--
-- Name: property_documents; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.property_documents (
    id text NOT NULL,
    property_id text NOT NULL,
    type public."PropertyDocumentType" NOT NULL,
    status public."PropertyDocumentStatus" DEFAULT 'PENDING'::public."PropertyDocumentStatus" NOT NULL,
    title text NOT NULL,
    file_path text,
    issued_at timestamp(3) without time zone,
    expires_at timestamp(3) without time zone,
    notes text,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) without time zone NOT NULL,
    file_name text,
    mime_type text,
    file_size integer,
    document_date timestamp(3) without time zone,
    uploaded_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


ALTER TABLE public.property_documents OWNER TO postgres;

--
-- Name: property_events; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.property_events (
    id text NOT NULL,
    property_id text NOT NULL,
    type public."PropertyEventType" NOT NULL,
    title text NOT NULL,
    description text,
    occurred_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    metadata jsonb,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    user_id text
);


ALTER TABLE public.property_events OWNER TO postgres;

--
-- Name: property_possessions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.property_possessions (
    id text NOT NULL,
    property_id text NOT NULL,
    status public."PossessionStatus" DEFAULT 'NOT_TAKEN'::public."PossessionStatus" NOT NULL,
    possession_date timestamp(3) without time zone,
    occupant text,
    notes text,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) without time zone NOT NULL,
    occupation_status public."OccupationStatus",
    key_received_date timestamp(3) without time zone,
    inspection_date timestamp(3) without time zone
);


ALTER TABLE public.property_possessions OWNER TO postgres;

--
-- Name: property_regularizations; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.property_regularizations (
    id text NOT NULL,
    property_id text NOT NULL,
    status public."RegularizationStatus" DEFAULT 'NOT_STARTED'::public."RegularizationStatus" NOT NULL,
    started_at timestamp(3) without time zone,
    completed_at timestamp(3) without time zone,
    notes text,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) without time zone NOT NULL
);


ALTER TABLE public.property_regularizations OWNER TO postgres;

--
-- Name: property_status_history; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.property_status_history (
    id text NOT NULL,
    property_id text NOT NULL,
    from_status public."PropertyStatus",
    to_status public."PropertyStatus" NOT NULL,
    changed_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


ALTER TABLE public.property_status_history OWNER TO postgres;

--
-- Name: regularization_tasks; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.regularization_tasks (
    id text NOT NULL,
    regularization_id text NOT NULL,
    title text NOT NULL,
    description text,
    status public."RegularizationTaskStatus" DEFAULT 'PENDING'::public."RegularizationTaskStatus" NOT NULL,
    due_date timestamp(3) without time zone,
    completed_at timestamp(3) without time zone,
    responsible text,
    notes text,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) without time zone NOT NULL,
    category public."RegularizationTaskCategory" DEFAULT 'OUTROS'::public."RegularizationTaskCategory" NOT NULL,
    cost numeric(14,2),
    sort_order integer DEFAULT 0 NOT NULL
);


ALTER TABLE public.regularization_tasks OWNER TO postgres;

--
-- Name: renovations; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.renovations (
    id text NOT NULL,
    property_id text NOT NULL,
    description text NOT NULL,
    supplier text,
    planned_amount numeric(14,2),
    actual_amount numeric(14,2),
    start_date timestamp(3) without time zone,
    end_date timestamp(3) without time zone,
    status public."RenovationStatus" DEFAULT 'PLANEJADA'::public."RenovationStatus" NOT NULL,
    contracted_amount numeric(14,2)
);


ALTER TABLE public.renovations OWNER TO postgres;

--
-- Name: sale_scenarios; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sale_scenarios (
    id text NOT NULL,
    property_id text NOT NULL,
    name text NOT NULL,
    status public."SaleScenarioStatus" DEFAULT 'DRAFT'::public."SaleScenarioStatus" NOT NULL,
    projected_sale_price numeric(14,2) NOT NULL,
    projected_brokerage numeric(14,2) DEFAULT 0 NOT NULL,
    projected_taxes numeric(14,2) DEFAULT 0 NOT NULL,
    expected_sale_date timestamp(3) without time zone,
    notes text,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) without time zone NOT NULL,
    brokerage_percent numeric(7,4),
    other_sale_costs numeric(14,2) DEFAULT 0 NOT NULL,
    net_profit numeric(14,2),
    roi numeric(10,4)
);


ALTER TABLE public.sale_scenarios OWNER TO postgres;

--
-- Name: sales; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.sales (
    id text NOT NULL,
    property_id text NOT NULL,
    buyer text NOT NULL,
    sale_amount numeric(14,2) NOT NULL,
    sale_date timestamp(3) without time zone NOT NULL,
    brokerage numeric(14,2) DEFAULT 0 NOT NULL,
    taxes numeric(14,2) DEFAULT 0 NOT NULL,
    notes text
);


ALTER TABLE public.sales OWNER TO postgres;

--
-- Name: users; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.users (
    id text NOT NULL,
    name text NOT NULL,
    email text NOT NULL,
    password_hash text NOT NULL,
    role public."Role" DEFAULT 'INVESTIDOR'::public."Role" NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp(3) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(3) without time zone NOT NULL
);


ALTER TABLE public.users OWNER TO postgres;

--
-- Data for Name: _prisma_migrations; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public._prisma_migrations (id, checksum, finished_at, migration_name, logs, rolled_back_at, started_at, applied_steps_count) FROM stdin;
c1eac698-73ee-473c-911f-3b712a574cdb	4bf7294e48bf16edd602f4af04936ec803be3246643733a1a62f9656ec41ab6c	2026-09-20 19:02:14.078022-03	20260920220214_init	\N	\N	2026-09-20 19:02:14.015831-03	1
f5fd72cc-c8b7-4304-a9b2-a0b78eda0ae2	15d5374faea1d73544bc3cb9f509daec2e1141f9451d849fddd175620715636e	2026-10-01 11:30:37.132187-03	20261001160000_complete_document_metadata	\N	\N	2026-10-01 11:30:37.128572-03	1
d7e1ad53-bbb8-4192-8954-31dcacde0003	e200d16e4569626b3fee8c8c8ce96f6931dbf5c27bab9f7ff259f63c8bd76402	2026-09-20 19:46:10.012096-03	20260920224609_init	\N	\N	2026-09-20 19:46:09.982703-03	1
a77a6b8e-f16f-47f3-88d0-8d03fa623c76	0a3156ddbcecb757fd62b21e4cb41486694061a159fff127ef8005e8b9e717d3	2026-09-20 19:52:55.238696-03	20260920225255_init	\N	\N	2026-09-20 19:52:55.232726-03	1
bcba9848-6baf-4fea-b29c-a2f6c4129c4d	97fb7a88ddf45b030bd4bda4b63e83799ded29a6c36a6c6febdc1bd420977ed1	2026-10-06 15:53:01.579369-03	20261006160000_add_expense_status	\N	\N	2026-10-06 15:53:01.494923-03	1
79582787-516f-43b5-9d63-36a89c8f38da	d74c41d51d324b5e69d907c1bfb3af35e768633bc04abc5f26d9f4633ae7a26f	2026-09-23 16:11:59.034244-03	20260923120000_add_partners	\N	\N	2026-09-23 16:11:58.993392-03	1
9704feea-21db-416e-a604-b90bf527aa9f	f4a5c6146d39544f1df93c773b72aa3e8828730dfdb80d6b8a459dd490db9f4c	2026-10-01 11:30:37.135542-03	20261001170000_complete_regularization_tasks	\N	\N	2026-10-01 11:30:37.132576-03	1
418ef77c-c2b0-4b97-94c5-689dec539ff4	14650577032e135157a2b3212aa4d38864b722adee4d478ff815c375dd3dd973	2026-09-23 16:26:45.871253-03	20260923123000_add_broker_to_auctions	\N	\N	2026-09-23 16:26:45.852989-03	1
62a1664a-8f4e-476b-976c-8ac29514674e	2ed388c2d1eda1e9e26a99288ec90764cad97717ca8e26cdaa0dc05f3c02f157	2026-09-23 16:48:26.141521-03	20260923130000_add_contractor_to_expenses	\N	\N	2026-09-23 16:48:26.129481-03	1
beecc1e2-f783-4e4e-b38e-9aa0255b8fd9	dff3d967fad2838bd2358f763c1f441e8fb716fb2b71963f66eb1bbe163e2e52	2026-09-23 17:13:51.882172-03	20260923133000_add_buyer_partner_type	\N	\N	2026-09-23 17:13:51.867986-03	1
1c7ee165-ea4d-4b9d-ac15-82e7d92ded46	09966eb061c42397850a183f669d4403be6cdca94cf2e037498e77c1cf712898	2026-10-01 11:30:37.137613-03	20261001180000_add_possession_occupation	\N	\N	2026-10-01 11:30:37.135921-03	1
dcede747-deb8-405b-b970-012b01bec2d3	81cf7f9446cc90484a3d75fcd6fd11f948934ff44ed9e5a64311266b1fc08875	2026-09-28 18:07:10.743614-03	20260928120000_add_property_negotiation_type	\N	\N	2026-09-28 18:07:10.716844-03	1
1d34da28-40d8-4a06-b3cc-d5be16d9aea1	be0e4ca428c26e5c81ef06efca6e695efa9ea94e169a85098fa05304046984fb	2026-09-28 18:07:10.747957-03	20260928130000_add_property_negotiation_deadline	\N	\N	2026-09-28 18:07:10.744086-03	1
399a24f2-9e34-45db-b9e0-927862c2eedd	ee163eeb3004ee1cc59f2e556ed71b144b541000c5ddcc241d9dcba011cceb2c	2026-09-29 09:52:57.830221-03	20260929120000_add_property_status_history	\N	\N	2026-09-29 09:52:57.716193-03	1
4f098b76-c5d6-4174-8aff-a8e8703b5397	f977ec9b3902fcbca8b4dc56072cd954e69aa20bd40232f0d1bd1a240d3d6603	2026-10-01 11:30:37.142582-03	20261001190000_add_event_audit	\N	\N	2026-10-01 11:30:37.138333-03	1
a848e9fd-c6fa-49ca-9008-60ccb98cb421	53f814ab38c7a44546c96c8dc535f24ec6b3bcb9cf96cf25bb3616d7a00e8a95	2026-10-01 11:30:37.119841-03	20261001130000_add_acquisition_property_lifecycle	\N	\N	2026-10-01 11:30:37.041759-03	1
63d92476-a9d0-40cd-a06f-944aeb8a3a3b	32144a782fe63c97e5907292435c4a4a0e34fbb11d32917689b0db4f5183d74e	2026-10-01 11:30:37.123334-03	20261001140000_add_acquisition_funding	\N	\N	2026-10-01 11:30:37.120383-03	1
38ec66f9-6a41-4cb6-be70-d80818e8e805	afe06144b23837a0a5e6f015b021cd893a9e0f30295b16ee981f2f5cacb69ac6	2026-10-01 11:30:37.128269-03	20261001150000_add_financial_cost_tracking	\N	\N	2026-10-01 11:30:37.123787-03	1
0298679a-f44c-4634-be40-692f898d742c	7622d27618cf2065dd65e028242233a03f28c2264d4ff170959083785184df7e	2026-10-01 11:30:37.146876-03	20261001200000_complete_sale_scenarios	\N	\N	2026-10-01 11:30:37.143123-03	1
8aeb626e-5927-4c54-8a57-654f3281784e	9a0546a0123ae0bc37e2169c50605000f13b490aa4d99f018fff3044c1b81096	2026-10-02 09:04:46.982485-03	20261002120000_order_properties_by_activity	\N	\N	2026-10-02 09:04:45.892351-03	1
e9fdbaff-135f-48d0-ac9c-e8ef5bfd9dce	f469d6c9f612e4a4ef4fc742d5c626b6a1934e49dd924861b4e2e94b71a354cd	2026-10-02 09:05:39.68337-03	20261002130000_backfill_property_activity	\N	\N	2026-10-02 09:05:39.658763-03	1
252768a3-9026-4849-89b9-adf35fc6b519	79a960280c2963107dde9ddf567f063bfa108649be789810624fa003dafa4c4f	2026-10-02 09:46:36.616765-03	20261002140000_fix_property_activity_timezone	\N	\N	2026-10-02 09:46:36.592195-03	1
\.


--
-- Data for Name: acquisitions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.acquisitions (id, property_id, purchase_price, purchase_date, status, source, notes, created_at, updated_at, auctioneer_commission, own_resources_amount, fgts_amount, financing_amount, other_resources_amount, acquisition_date, payment_date, payment_method) FROM stdin;
b8954777-3649-44f1-a02a-11b9be23acec	3715ed79-b79b-43e1-abba-9c9d6702769f	62698.00	\N	COMPLETED	DIRECT	\N	2026-10-02 14:30:36.194	2026-10-02 14:30:36.194	\N	\N	\N	62698.00	\N	2026-10-02 00:00:00	2026-10-02 00:00:00	FINANCING
b42b715d-cbfd-4bb5-a294-20a2ca41a315	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	63003.03	\N	COMPLETED	DIRECT	\N	2026-10-01 14:46:31.801	2026-10-02 17:03:39.37	\N	20003.03	43000.00	\N	\N	2026-09-29 00:00:00	2026-09-30 00:00:00	FGTS_AND_OWN_RESOURCES
\.


--
-- Data for Name: auctions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.auctions (id, property_id, auctioneer, portal, process_number, appraisal_value, minimum_value, auction_value, auction_date, acquisition_date, notes, broker) FROM stdin;
3125c37a-8410-4d91-88de-3b847a7513bb	ba98d9e3-b128-4d98-b19f-3a78afb8b4e1	Leiloeiro Oficial	\N	\N	\N	\N	180000.00	2026-09-20 22:02:15.181	\N	\N	\N
ffd7e985-f1ce-43db-9cb0-d9040c650a2f	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	Venda direta Caixa			\N	\N	63003.00	2026-09-29 00:00:00	\N		André Luis Araújo
2c706a67-846a-4a74-9c7a-6adcfc17bfdf	3715ed79-b79b-43e1-abba-9c9d6702769f	Venda direta Caixa			\N	\N	62698.00	2026-10-02 00:00:00	\N		André Luis Araújo
\.


--
-- Data for Name: checklist_items; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.checklist_items (id, checklist_id, category, title, description, status, responsible, due_date, completed_at, notes, sort_order, phase, stage, task) FROM stdin;
8071bd7c-c401-4867-a0ec-f2822663b16b	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Conferência	Conferir número do imóvel CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	0	ANTES DO LANCE	Conferência	Conferir número do imóvel CAIXA
a1d269d8-50e6-42ce-8845-c412f872ae38	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Conferência	Conferir matrícula, endereço e áreas	\N	PENDENTE	Comprador	\N	\N	\N	1	ANTES DO LANCE	Conferência	Conferir matrícula, endereço e áreas
37ec23bf-5962-474b-a09c-13341c2ae6b8	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Jurídico	Solicitar matrícula atualizada	\N	PENDENTE	Advogado	\N	\N	\N	2	ANTES DO LANCE	Jurídico	Solicitar matrícula atualizada
297795ca-88fc-4437-aae0-601a4f5b6f59	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames	\N	PENDENTE	Advogado	\N	\N	\N	3	ANTES DO LANCE	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames
3d844a4e-2e08-45f3-a07e-a2e78b3f8fc4	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante	\N	PENDENTE	Advogado	\N	\N	\N	4	ANTES DO LANCE	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante
54bb790e-d282-43d5-8a9a-627ae2e0cae4	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Condomínio	Solicitar declaração de débitos condominiais	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	5	ANTES DO LANCE	Condomínio	Solicitar declaração de débitos condominiais
54957adc-a644-4475-abf8-669096db5363	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Condomínio	Verificar extras extraordinárias e cobranças futuras	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	6	ANTES DO LANCE	Condomínio	Verificar extras extraordinárias e cobranças futuras
adc5351d-7319-48ec-be12-bc1a70db19ec	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Prefeitura	Consultar IPTU e débitos municipais	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	7	ANTES DO LANCE	Prefeitura	Consultar IPTU e débitos municipais
f00c9127-3c13-4350-aa32-53af36844b53	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Prefeitura	Conferir cadastro e área do imóvel	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	8	ANTES DO LANCE	Prefeitura	Conferir cadastro e área do imóvel
59c27c92-8679-4265-8842-759865d8a571	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Tributário	Estimar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	9	ANTES DO LANCE	Tributário	Estimar ITBI
f643778a-bb12-4d6a-bdfe-f67fa8b1ff37	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Vistoria	Verificar estado físico do imóvel	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	10	ANTES DO LANCE	Vistoria	Verificar estado físico do imóvel
516641c3-c9ad-47b0-87a2-3563d521dc3e	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Vistoria	Estimar custo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	11	ANTES DO LANCE	Vistoria	Estimar custo da reforma
a7720271-cf43-4fa0-8f08-441f9ec47733	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Ocupação	Confirmar se o imóvel está vazio ou ocupado	\N	PENDENTE	Corretor / Advogado	\N	\N	\N	12	ANTES DO LANCE	Ocupação	Confirmar se o imóvel está vazio ou ocupado
70cad712-c748-4d30-9f59-066bfa260971	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Financeiro	Levantar preço de mercado e preço provável de revenda	\N	PENDENTE	Corretor	\N	\N	\N	13	ANTES DO LANCE	Financeiro	Levantar preço de mercado e preço provável de revenda
168a2834-3d50-4348-ba93-551a2f58734f	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Financeiro	Calcular investimento total projetado	\N	PENDENTE	Comprador	\N	\N	\N	14	ANTES DO LANCE	Financeiro	Calcular investimento total projetado
0a581848-7d77-4880-a6fa-ff3d552af39b	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto	\N	PENDENTE	Comprador	\N	\N	\N	15	ANTES DO LANCE	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto
792ecd1e-2d51-431a-b0a3-46eefbc879f5	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA	\N	PENDENTE	CAIXA / CCA	\N	\N	\N	16	ANTES DO LANCE	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA
df10fc30-5345-4dc7-8079-5f6d6582f6e1	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Leilão	Registrar comprovante do lance vencedor	\N	PENDENTE	Comprador	\N	\N	\N	17	ARREMATAÇÃO	Leilão	Registrar comprovante do lance vencedor
2e55bcd3-36c5-4b36-83c2-993d7483a571	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Documentação	Guardar edital, termo e comunicações da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	18	ARREMATAÇÃO	Documentação	Guardar edital, termo e comunicações da arrematação
f919a592-5fbf-4217-99c7-61c0e872474b	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Pagamento	Pagar comissão de 5% ao leiloeiro	\N	PENDENTE	Comprador	\N	\N	\N	19	ARREMATAÇÃO	Pagamento	Pagar comissão de 5% ao leiloeiro
738f76fc-c06d-4baa-9352-553bb2761978	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	CAIXA	Acompanhar homologação da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	20	ARREMATAÇÃO	CAIXA	Acompanhar homologação da arrematação
2a6df8f3-1721-4e13-ba10-f280e644265f	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento	\N	PENDENTE	Comprador	\N	\N	\N	21	ARREMATAÇÃO	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento
c86a8ed5-9e46-48a3-ad09-16fa36e93642	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	CAIXA	Selecionar agência de contratação	\N	PENDENTE	Comprador	\N	\N	\N	22	PÓS-ARREMATAÇÃO	CAIXA	Selecionar agência de contratação
4bb71398-7ba8-48c0-88e4-54f327a73ebf	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	23	PÓS-ARREMATAÇÃO	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA
2185f405-3a6d-49ff-b6a1-706b920cf706	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Pagamento	Emitir boleto conforme orientação da CAIXA	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	24	PÓS-ARREMATAÇÃO	Pagamento	Emitir boleto conforme orientação da CAIXA
d22ece77-0089-4c75-94d4-84d03da72a08	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Pagamento	Pagar recursos próprios dentro do prazo do edital	\N	PENDENTE	Comprador	\N	\N	\N	25	PÓS-ARREMATAÇÃO	Pagamento	Pagar recursos próprios dentro do prazo do edital
0da6d448-2a20-41e3-b278-8482e654dd4c	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Documentação	Receber documentação da CAIXA	\N	PENDENTE	Corretor / CAIXA	\N	\N	\N	26	PÓS-ARREMATAÇÃO	Documentação	Receber documentação da CAIXA
007e5251-07f7-408a-8fcb-678f1368f11e	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Escritura	Contratar tabelião e providenciar escritura, quando aplicável	\N	PENDENTE	Tabelião	\N	\N	\N	27	PÓS-ARREMATAÇÃO	Escritura	Contratar tabelião e providenciar escritura, quando aplicável
fe6aa0b9-d0cb-487e-9cf8-7272a8a1db55	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	ITBI	Solicitar e pagar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	28	PÓS-ARREMATAÇÃO	ITBI	Solicitar e pagar ITBI
1831639f-0faf-4dba-87bc-22229e4dfcc7	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Registro	Protocolar escritura/contrato no Registro de Imóveis	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	29	PÓS-ARREMATAÇÃO	Registro	Protocolar escritura/contrato no Registro de Imóveis
0c08f34f-285f-416a-8ff4-0c095a9584f4	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Registro	Obter matrícula atualizada com transferência para o comprador	\N	PENDENTE	Cartório	\N	\N	\N	30	PÓS-ARREMATAÇÃO	Registro	Obter matrícula atualizada com transferência para o comprador
e7e5751a-e891-4e2a-a6bb-4e6d3664c656	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Prefeitura	Atualizar proprietário no cadastro municipal	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	31	PÓS-ARREMATAÇÃO	Prefeitura	Atualizar proprietário no cadastro municipal
61903319-ca4b-497b-a6a3-c6b1eab01485	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Condomínio	Atualizar cadastro do proprietário no condomínio	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	32	PÓS-ARREMATAÇÃO	Condomínio	Atualizar cadastro do proprietário no condomínio
ddba625c-79d6-4be6-9a0f-d013da0fc44d	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Imóvel vazio	Receber chaves e realizar vistoria inicial	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	33	PÓS-ARREMATAÇÃO	Imóvel vazio	Receber chaves e realizar vistoria inicial
b9ca51f6-42c9-4282-bb16-1c60ef5dea24	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel	\N	PENDENTE	Comprador	\N	\N	\N	34	POSSE	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel
b5ad8e37-d69c-4509-9adc-948d3860834a	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Imóvel ocupado	Não realizar retirada por conta própria	\N	PENDENTE	Comprador	\N	\N	\N	35	POSSE	Imóvel ocupado	Não realizar retirada por conta própria
dfb969ba-3b48-474a-a19c-b1a40533d593	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Imóvel ocupado	Analisar estratégia de desocupação com advogado	\N	PENDENTE	Advogado	\N	\N	\N	36	POSSE	Imóvel ocupado	Analisar estratégia de desocupação com advogado
d5366ce2-0826-4bb3-86c6-447b8a0b2630	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada	\N	PENDENTE	Advogado	\N	\N	\N	37	POSSE	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada
0573fbe2-a66c-42a5-a080-54bc7a2b5f50	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Imóvel ocupado	Ajuizar medida judicial, se necessária	\N	PENDENTE	Advogado	\N	\N	\N	38	POSSE	Imóvel ocupado	Ajuizar medida judicial, se necessária
f13fb2bc-939a-4ece-bc71-55fb58e1eb65	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Planejamento	Elaborar orçamento e escopo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	39	REFORMA	Planejamento	Elaborar orçamento e escopo da reforma
9aaef01c-20d0-4e3a-bdeb-483fc271150f	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Execução	Contratar mão de obra	\N	PENDENTE	Comprador	\N	\N	\N	40	REFORMA	Execução	Contratar mão de obra
ca54e6ae-4745-4d78-9540-877d6546c292	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Execução	Executar reforma	\N	PENDENTE	Prestadores	\N	\N	\N	41	REFORMA	Execução	Executar reforma
fee883d7-6edb-4e6e-a21b-0a6adbcdc2b0	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Finalização	Fazer limpeza e preparação para venda	\N	PENDENTE	Prestadores	\N	\N	\N	42	REFORMA	Finalização	Fazer limpeza e preparação para venda
02881b49-f9e5-4161-aa88-00db5158c28f	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Mercado	Atualizar avaliação de mercado após reforma	\N	PENDENTE	Corretor	\N	\N	\N	43	VENDA	Mercado	Atualizar avaliação de mercado após reforma
80a34145-c8c2-44c4-b6c5-58e2f0c06737	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Financeiro	Definir preço de anúncio e preço mínimo	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	44	VENDA	Financeiro	Definir preço de anúncio e preço mínimo
16542bb9-d1de-4b65-ae17-e6f3143aac61	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Tributário	Calcular eventual ganho de capital e impostos	\N	PENDENTE	Contador	\N	\N	\N	45	VENDA	Tributário	Calcular eventual ganho de capital e impostos
ad9f673d-2a44-4060-af17-3e8d902ec497	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Comercial	Publicar imóvel e conduzir visitas	\N	PENDENTE	Corretor	\N	\N	\N	46	VENDA	Comercial	Publicar imóvel e conduzir visitas
c4995edd-da79-4d0a-bb59-96ddf8fc744a	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Fechamento	Vender e receber recursos	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	47	VENDA	Fechamento	Vender e receber recursos
da0d2e3e-73e9-4387-b195-f1b511374c94	96a8e37a-97b2-4a73-989a-c2a37b19eb1c	Fechamento	Quitar eventual financiamento e calcular lucro líquido	\N	PENDENTE	Comprador / Contador	\N	\N	\N	48	VENDA	Fechamento	Quitar eventual financiamento e calcular lucro líquido
6981b69a-4c1f-4241-a207-eae3e3f5dc23	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Conferência	Conferir número do imóvel CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	0	ANTES DO LANCE	Conferência	Conferir número do imóvel CAIXA
01b8820d-ccad-44bc-9e7a-f432542c6397	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Conferência	Conferir matrícula, endereço e áreas	\N	PENDENTE	Comprador	\N	\N	\N	1	ANTES DO LANCE	Conferência	Conferir matrícula, endereço e áreas
abe342fb-d7b1-40a7-9a79-be96db868dc0	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Jurídico	Solicitar matrícula atualizada	\N	PENDENTE	Advogado	\N	\N	\N	2	ANTES DO LANCE	Jurídico	Solicitar matrícula atualizada
0840d2b4-73c9-472a-be70-33b860587ea0	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames	\N	PENDENTE	Advogado	\N	\N	\N	3	ANTES DO LANCE	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames
cc1098b7-3250-49fa-8596-83a2afa97f48	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante	\N	PENDENTE	Advogado	\N	\N	\N	4	ANTES DO LANCE	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante
2164fb1f-ec6c-485a-8215-4310900dc7c3	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Condomínio	Solicitar declaração de débitos condominiais	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	5	ANTES DO LANCE	Condomínio	Solicitar declaração de débitos condominiais
15b597ed-0e4d-499c-8fd4-faf72210457f	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Condomínio	Verificar extras extraordinárias e cobranças futuras	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	6	ANTES DO LANCE	Condomínio	Verificar extras extraordinárias e cobranças futuras
2788179f-86ba-4ef4-affa-d15d0517386b	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Prefeitura	Consultar IPTU e débitos municipais	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	7	ANTES DO LANCE	Prefeitura	Consultar IPTU e débitos municipais
906e2f85-fe64-4b87-a412-a74012b3f157	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Prefeitura	Conferir cadastro e área do imóvel	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	8	ANTES DO LANCE	Prefeitura	Conferir cadastro e área do imóvel
2d608fdc-edb6-4d18-b628-03e75a4d406e	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Tributário	Estimar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	9	ANTES DO LANCE	Tributário	Estimar ITBI
e90e4c43-8496-46bc-964d-3262fd077740	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Vistoria	Verificar estado físico do imóvel	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	10	ANTES DO LANCE	Vistoria	Verificar estado físico do imóvel
728e8f8f-98c1-4a0b-9579-83cc4cce92b4	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Vistoria	Estimar custo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	11	ANTES DO LANCE	Vistoria	Estimar custo da reforma
5f3f2a14-e977-45ff-b24e-922d0f9fcbc7	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Ocupação	Confirmar se o imóvel está vazio ou ocupado	\N	PENDENTE	Corretor / Advogado	\N	\N	\N	12	ANTES DO LANCE	Ocupação	Confirmar se o imóvel está vazio ou ocupado
5511bf15-eeb2-42f3-ba91-0600c24f1203	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Financeiro	Levantar preço de mercado e preço provável de revenda	\N	PENDENTE	Corretor	\N	\N	\N	13	ANTES DO LANCE	Financeiro	Levantar preço de mercado e preço provável de revenda
2593ba7d-1efb-43e4-9197-461700b64dea	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Financeiro	Calcular investimento total projetado	\N	PENDENTE	Comprador	\N	\N	\N	14	ANTES DO LANCE	Financeiro	Calcular investimento total projetado
267a43c9-51b7-4a55-992b-9ca1da25b97a	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto	\N	PENDENTE	Comprador	\N	\N	\N	15	ANTES DO LANCE	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto
72b61080-a608-4adf-bd76-c65650a64402	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA	\N	PENDENTE	CAIXA / CCA	\N	\N	\N	16	ANTES DO LANCE	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA
40e377c3-e118-4c0e-a68c-fe1ef447795f	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Leilão	Registrar comprovante do lance vencedor	\N	PENDENTE	Comprador	\N	\N	\N	17	ARREMATAÇÃO	Leilão	Registrar comprovante do lance vencedor
0a44eb0f-dd27-42da-9092-b24ac566d291	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Documentação	Guardar edital, termo e comunicações da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	18	ARREMATAÇÃO	Documentação	Guardar edital, termo e comunicações da arrematação
73bba74e-2148-4845-a69a-e6c3dd9d0ea6	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Pagamento	Pagar comissão de 5% ao leiloeiro	\N	PENDENTE	Comprador	\N	\N	\N	19	ARREMATAÇÃO	Pagamento	Pagar comissão de 5% ao leiloeiro
a21b7a4b-a486-4a32-9bc3-ccfad6ac57fc	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	CAIXA	Acompanhar homologação da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	20	ARREMATAÇÃO	CAIXA	Acompanhar homologação da arrematação
31eb460f-09ab-455c-b119-e05c4129e9c3	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento	\N	PENDENTE	Comprador	\N	\N	\N	21	ARREMATAÇÃO	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento
31398849-cd49-43ce-a770-80cb3ad97db0	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	CAIXA	Selecionar agência de contratação	\N	PENDENTE	Comprador	\N	\N	\N	22	PÓS-ARREMATAÇÃO	CAIXA	Selecionar agência de contratação
3e3ebc7c-278e-4098-bbf5-b2fa0f2f786b	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	23	PÓS-ARREMATAÇÃO	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA
4ef364ee-2a69-4d95-bd4b-31ea3506dbe3	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Pagamento	Emitir boleto conforme orientação da CAIXA	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	24	PÓS-ARREMATAÇÃO	Pagamento	Emitir boleto conforme orientação da CAIXA
22b69d52-7320-4c5b-9e9c-a9f5f4d02ab9	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Pagamento	Pagar recursos próprios dentro do prazo do edital	\N	PENDENTE	Comprador	\N	\N	\N	25	PÓS-ARREMATAÇÃO	Pagamento	Pagar recursos próprios dentro do prazo do edital
cb3f1e22-82f6-419c-a9e7-c22b489a6736	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Documentação	Receber documentação da CAIXA	\N	PENDENTE	Corretor / CAIXA	\N	\N	\N	26	PÓS-ARREMATAÇÃO	Documentação	Receber documentação da CAIXA
b8b94515-51e9-48f3-80a8-3501004e5d11	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Escritura	Contratar tabelião e providenciar escritura, quando aplicável	\N	PENDENTE	Tabelião	\N	\N	\N	27	PÓS-ARREMATAÇÃO	Escritura	Contratar tabelião e providenciar escritura, quando aplicável
ffc62c13-8a23-48f7-94be-9511f5760e44	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	ITBI	Solicitar e pagar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	28	PÓS-ARREMATAÇÃO	ITBI	Solicitar e pagar ITBI
05e00242-31ef-4d34-842c-55f411b318ad	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Registro	Protocolar escritura/contrato no Registro de Imóveis	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	29	PÓS-ARREMATAÇÃO	Registro	Protocolar escritura/contrato no Registro de Imóveis
68a362bc-d018-415b-a4dc-4694da86f9d9	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Registro	Obter matrícula atualizada com transferência para o comprador	\N	PENDENTE	Cartório	\N	\N	\N	30	PÓS-ARREMATAÇÃO	Registro	Obter matrícula atualizada com transferência para o comprador
964159ef-c47b-4b08-87c2-f6bca7b3960a	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Prefeitura	Atualizar proprietário no cadastro municipal	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	31	PÓS-ARREMATAÇÃO	Prefeitura	Atualizar proprietário no cadastro municipal
8a902d27-9eba-417a-9f4c-5a6b51e3fafe	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Condomínio	Atualizar cadastro do proprietário no condomínio	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	32	PÓS-ARREMATAÇÃO	Condomínio	Atualizar cadastro do proprietário no condomínio
9b3764ac-a97d-4dcb-aac4-cb42bf58ca12	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Imóvel vazio	Receber chaves e realizar vistoria inicial	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	33	PÓS-ARREMATAÇÃO	Imóvel vazio	Receber chaves e realizar vistoria inicial
0081e21c-fff4-4892-8fc9-5921095b480c	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel	\N	PENDENTE	Comprador	\N	\N	\N	34	POSSE	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel
b31110a0-dafd-4307-8bf7-7edb53a1f732	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Imóvel ocupado	Não realizar retirada por conta própria	\N	PENDENTE	Comprador	\N	\N	\N	35	POSSE	Imóvel ocupado	Não realizar retirada por conta própria
c260d3cd-eeb1-41e5-8e48-5c7d5a272ba1	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Imóvel ocupado	Analisar estratégia de desocupação com advogado	\N	PENDENTE	Advogado	\N	\N	\N	36	POSSE	Imóvel ocupado	Analisar estratégia de desocupação com advogado
6b5dd1b8-1074-4a1c-9f4f-73953533c303	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada	\N	PENDENTE	Advogado	\N	\N	\N	37	POSSE	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada
cda447db-90f3-4679-852b-2b786c516b11	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Imóvel ocupado	Ajuizar medida judicial, se necessária	\N	PENDENTE	Advogado	\N	\N	\N	38	POSSE	Imóvel ocupado	Ajuizar medida judicial, se necessária
72f50185-d3ea-402f-a07f-4792aaeee423	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Planejamento	Elaborar orçamento e escopo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	39	REFORMA	Planejamento	Elaborar orçamento e escopo da reforma
94d4058e-d409-46e4-bc09-e377d52f8cb1	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Execução	Contratar mão de obra	\N	PENDENTE	Comprador	\N	\N	\N	40	REFORMA	Execução	Contratar mão de obra
f5ad9a15-e180-43c7-b927-6427acfe0942	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Execução	Executar reforma	\N	PENDENTE	Prestadores	\N	\N	\N	41	REFORMA	Execução	Executar reforma
4a7e293f-b77f-44a7-bc1a-918bd850bd4d	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Finalização	Fazer limpeza e preparação para venda	\N	PENDENTE	Prestadores	\N	\N	\N	42	REFORMA	Finalização	Fazer limpeza e preparação para venda
097aad9d-0108-41a1-b38f-577a861a92d0	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Mercado	Atualizar avaliação de mercado após reforma	\N	PENDENTE	Corretor	\N	\N	\N	43	VENDA	Mercado	Atualizar avaliação de mercado após reforma
8f9320a7-1eda-4914-9e65-7a9a3c678725	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Financeiro	Definir preço de anúncio e preço mínimo	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	44	VENDA	Financeiro	Definir preço de anúncio e preço mínimo
615226d4-5ffb-4b1d-a44b-7a6c71c990ea	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Tributário	Calcular eventual ganho de capital e impostos	\N	PENDENTE	Contador	\N	\N	\N	45	VENDA	Tributário	Calcular eventual ganho de capital e impostos
0262fb02-c0da-484b-ba1e-0c20a2293b7d	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Comercial	Publicar imóvel e conduzir visitas	\N	PENDENTE	Corretor	\N	\N	\N	46	VENDA	Comercial	Publicar imóvel e conduzir visitas
e0d7eacc-d67a-4c31-ba35-8ba62b7204d9	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Fechamento	Vender e receber recursos	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	47	VENDA	Fechamento	Vender e receber recursos
d9e47313-fbf5-4de5-8417-0fbc95291231	c1bd41e5-3cae-406e-9ef2-dbc479cdde77	Fechamento	Quitar eventual financiamento e calcular lucro líquido	\N	PENDENTE	Comprador / Contador	\N	\N	\N	48	VENDA	Fechamento	Quitar eventual financiamento e calcular lucro líquido
de1e6d51-70bd-4992-aabc-babe190befe5	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Conferência	Conferir número do imóvel CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	0	ANTES DO LANCE	Conferência	Conferir número do imóvel CAIXA
27554e87-3de3-4e35-a3c1-22a93cd7bdd5	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Conferência	Conferir matrícula, endereço e áreas	\N	PENDENTE	Comprador	\N	\N	\N	1	ANTES DO LANCE	Conferência	Conferir matrícula, endereço e áreas
91cb88e6-295b-4f5d-a10b-12bacf4f81f0	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Jurídico	Solicitar matrícula atualizada	\N	PENDENTE	Advogado	\N	\N	\N	2	ANTES DO LANCE	Jurídico	Solicitar matrícula atualizada
47baa72a-b986-4120-8bb9-1a7d1a6baddf	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames	\N	PENDENTE	Advogado	\N	\N	\N	3	ANTES DO LANCE	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames
f08f13e5-63d8-4034-ada9-9a1b5aaf0785	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante	\N	PENDENTE	Advogado	\N	\N	\N	4	ANTES DO LANCE	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante
fed3d6b6-998d-4634-a8d2-2e48bfafe905	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Condomínio	Solicitar declaração de débitos condominiais	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	5	ANTES DO LANCE	Condomínio	Solicitar declaração de débitos condominiais
db09f89a-c2a1-4cc4-836d-36c293e1da82	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Condomínio	Verificar extras extraordinárias e cobranças futuras	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	6	ANTES DO LANCE	Condomínio	Verificar extras extraordinárias e cobranças futuras
3a569cd3-fab5-439e-aa50-d4e6c34038f2	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Prefeitura	Consultar IPTU e débitos municipais	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	7	ANTES DO LANCE	Prefeitura	Consultar IPTU e débitos municipais
ff31218e-66da-498c-b845-d0df7b95853e	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Prefeitura	Conferir cadastro e área do imóvel	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	8	ANTES DO LANCE	Prefeitura	Conferir cadastro e área do imóvel
f1c275e2-5266-4b4a-aca5-3d3f97a4c784	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Tributário	Estimar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	9	ANTES DO LANCE	Tributário	Estimar ITBI
826bbf95-1e56-4005-9c63-58d6c45c7f4a	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Vistoria	Verificar estado físico do imóvel	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	10	ANTES DO LANCE	Vistoria	Verificar estado físico do imóvel
213736be-63f4-42a3-83d0-1425f8b98d3c	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Vistoria	Estimar custo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	11	ANTES DO LANCE	Vistoria	Estimar custo da reforma
e3d848ee-51c5-4d7c-a3af-b404dd6fb0b6	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Ocupação	Confirmar se o imóvel está vazio ou ocupado	\N	PENDENTE	Corretor / Advogado	\N	\N	\N	12	ANTES DO LANCE	Ocupação	Confirmar se o imóvel está vazio ou ocupado
d0b4da77-df21-490e-b514-3ca8275f26d1	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Financeiro	Levantar preço de mercado e preço provável de revenda	\N	PENDENTE	Corretor	\N	\N	\N	13	ANTES DO LANCE	Financeiro	Levantar preço de mercado e preço provável de revenda
045e108a-f94a-454b-8c79-0d8b1ad11025	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Financeiro	Calcular investimento total projetado	\N	PENDENTE	Comprador	\N	\N	\N	14	ANTES DO LANCE	Financeiro	Calcular investimento total projetado
36ed143a-66e0-46f2-879b-bceda85a881f	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Comercial	Publicar imóvel e conduzir visitas	\N	PENDENTE	Corretor	\N	\N	\N	46	VENDA	Comercial	Publicar imóvel e conduzir visitas
a72656fd-438d-47e0-9054-2a692bfdb26e	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto	\N	PENDENTE	Comprador	\N	\N	\N	15	ANTES DO LANCE	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto
31ec183b-db64-408d-b0c0-ff011ece1ca7	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA	\N	PENDENTE	CAIXA / CCA	\N	\N	\N	16	ANTES DO LANCE	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA
ad944b4a-5644-49a1-8102-54ee5cea843d	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Leilão	Registrar comprovante do lance vencedor	\N	PENDENTE	Comprador	\N	\N	\N	17	ARREMATAÇÃO	Leilão	Registrar comprovante do lance vencedor
aef79ac5-9681-4577-92e3-c65e516376c7	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Documentação	Guardar edital, termo e comunicações da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	18	ARREMATAÇÃO	Documentação	Guardar edital, termo e comunicações da arrematação
7ca24a86-488e-4cb1-ab50-35ce7f5a14f0	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Pagamento	Pagar comissão de 5% ao leiloeiro	\N	PENDENTE	Comprador	\N	\N	\N	19	ARREMATAÇÃO	Pagamento	Pagar comissão de 5% ao leiloeiro
47b1a421-a4f8-4ad7-b47c-96933e464437	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	CAIXA	Acompanhar homologação da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	20	ARREMATAÇÃO	CAIXA	Acompanhar homologação da arrematação
0d7a8a16-4b03-4d37-821b-d7dbd37a7ead	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento	\N	PENDENTE	Comprador	\N	\N	\N	21	ARREMATAÇÃO	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento
ef8f1f71-ee7b-4534-81c0-14cf61fa90d1	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	CAIXA	Selecionar agência de contratação	\N	PENDENTE	Comprador	\N	\N	\N	22	PÓS-ARREMATAÇÃO	CAIXA	Selecionar agência de contratação
f777276d-d23b-4c60-9543-728fe1f0c020	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	23	PÓS-ARREMATAÇÃO	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA
0e4be5dc-55f3-4f5c-b529-78937b2b3b9d	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Pagamento	Emitir boleto conforme orientação da CAIXA	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	24	PÓS-ARREMATAÇÃO	Pagamento	Emitir boleto conforme orientação da CAIXA
17cb559d-7a5f-479b-8ff5-359c98bcc0ba	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Pagamento	Pagar recursos próprios dentro do prazo do edital	\N	PENDENTE	Comprador	\N	\N	\N	25	PÓS-ARREMATAÇÃO	Pagamento	Pagar recursos próprios dentro do prazo do edital
fbf4a9d7-ba1e-4993-b0e7-d36bcfb7e528	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Documentação	Receber documentação da CAIXA	\N	PENDENTE	Corretor / CAIXA	\N	\N	\N	26	PÓS-ARREMATAÇÃO	Documentação	Receber documentação da CAIXA
85e32783-908c-411a-9079-d2443a59699b	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Escritura	Contratar tabelião e providenciar escritura, quando aplicável	\N	PENDENTE	Tabelião	\N	\N	\N	27	PÓS-ARREMATAÇÃO	Escritura	Contratar tabelião e providenciar escritura, quando aplicável
42a1c838-4511-4738-98d9-09a9c1117730	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	ITBI	Solicitar e pagar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	28	PÓS-ARREMATAÇÃO	ITBI	Solicitar e pagar ITBI
15d5ecfa-fbd7-45db-867e-23cb1207f70f	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Registro	Protocolar escritura/contrato no Registro de Imóveis	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	29	PÓS-ARREMATAÇÃO	Registro	Protocolar escritura/contrato no Registro de Imóveis
37a53356-c7a8-4c8b-a940-f5743f6a33aa	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Registro	Obter matrícula atualizada com transferência para o comprador	\N	PENDENTE	Cartório	\N	\N	\N	30	PÓS-ARREMATAÇÃO	Registro	Obter matrícula atualizada com transferência para o comprador
b2affe34-d62e-4fa6-a23c-631a2c52378c	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Prefeitura	Atualizar proprietário no cadastro municipal	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	31	PÓS-ARREMATAÇÃO	Prefeitura	Atualizar proprietário no cadastro municipal
a3572fcb-e324-4040-b5e8-0cf1ad48782e	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Condomínio	Atualizar cadastro do proprietário no condomínio	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	32	PÓS-ARREMATAÇÃO	Condomínio	Atualizar cadastro do proprietário no condomínio
edf3ce5f-03d8-479f-b86a-7af3a0a379ef	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Imóvel vazio	Receber chaves e realizar vistoria inicial	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	33	PÓS-ARREMATAÇÃO	Imóvel vazio	Receber chaves e realizar vistoria inicial
6f00986b-3ec1-4376-aa2e-3e53d83c5794	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel	\N	PENDENTE	Comprador	\N	\N	\N	34	POSSE	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel
b8c8764c-b3d1-4a1b-8e44-6727ed206902	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Imóvel ocupado	Não realizar retirada por conta própria	\N	PENDENTE	Comprador	\N	\N	\N	35	POSSE	Imóvel ocupado	Não realizar retirada por conta própria
e4b6b66b-bd81-41ea-8685-956cbf54dcc7	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Imóvel ocupado	Analisar estratégia de desocupação com advogado	\N	PENDENTE	Advogado	\N	\N	\N	36	POSSE	Imóvel ocupado	Analisar estratégia de desocupação com advogado
66b1c219-c7f5-40d2-86c5-a0d56814835e	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada	\N	PENDENTE	Advogado	\N	\N	\N	37	POSSE	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada
60ccae7c-5b4c-49a3-826a-9619056d092e	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Imóvel ocupado	Ajuizar medida judicial, se necessária	\N	PENDENTE	Advogado	\N	\N	\N	38	POSSE	Imóvel ocupado	Ajuizar medida judicial, se necessária
85facea4-92be-4ccd-b318-0f058b42d022	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Planejamento	Elaborar orçamento e escopo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	39	REFORMA	Planejamento	Elaborar orçamento e escopo da reforma
e1269b32-00d5-4053-b43f-4e17c1cd16b0	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Execução	Contratar mão de obra	\N	PENDENTE	Comprador	\N	\N	\N	40	REFORMA	Execução	Contratar mão de obra
421caf89-f20e-4e1a-a4a7-087ba328ec52	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Execução	Executar reforma	\N	PENDENTE	Prestadores	\N	\N	\N	41	REFORMA	Execução	Executar reforma
3928f1a1-ad9e-4f0c-ad44-9e376c4a1c52	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Finalização	Fazer limpeza e preparação para venda	\N	PENDENTE	Prestadores	\N	\N	\N	42	REFORMA	Finalização	Fazer limpeza e preparação para venda
24082bc1-60dd-4b7f-bb40-9bdb8050f5e2	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Mercado	Atualizar avaliação de mercado após reforma	\N	PENDENTE	Corretor	\N	\N	\N	43	VENDA	Mercado	Atualizar avaliação de mercado após reforma
1871cbe3-265c-4ad2-aaa4-ad797eb209d6	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Financeiro	Definir preço de anúncio e preço mínimo	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	44	VENDA	Financeiro	Definir preço de anúncio e preço mínimo
038a0708-68fb-463f-9c5f-e69c7a84297e	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Tributário	Calcular eventual ganho de capital e impostos	\N	PENDENTE	Contador	\N	\N	\N	45	VENDA	Tributário	Calcular eventual ganho de capital e impostos
e601e5ea-d10b-407c-9637-5f2f3682c134	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Fechamento	Vender e receber recursos	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	47	VENDA	Fechamento	Vender e receber recursos
d70d317f-13fe-4b2f-8819-1451b1630906	f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	Fechamento	Quitar eventual financiamento e calcular lucro líquido	\N	PENDENTE	Comprador / Contador	\N	\N	\N	48	VENDA	Fechamento	Quitar eventual financiamento e calcular lucro líquido
ff0d59a1-4a6d-40be-9683-94255dbd93f3	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Conferência	Conferir número do imóvel CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	0	ANTES DO LANCE	Conferência	Conferir número do imóvel CAIXA
6b69cde3-687b-4a52-ae0c-4ac689ecf1c1	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Conferência	Conferir matrícula, endereço e áreas	\N	PENDENTE	Comprador	\N	\N	\N	1	ANTES DO LANCE	Conferência	Conferir matrícula, endereço e áreas
f15055c5-353f-43b4-b91e-728923638b2f	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Jurídico	Solicitar matrícula atualizada	\N	PENDENTE	Advogado	\N	\N	\N	2	ANTES DO LANCE	Jurídico	Solicitar matrícula atualizada
2f8427ee-4c3c-41c8-8c14-46cdd9540492	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames	\N	PENDENTE	Advogado	\N	\N	\N	3	ANTES DO LANCE	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames
2967e63c-20b0-4811-ba20-cf4f91892418	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante	\N	PENDENTE	Advogado	\N	\N	\N	4	ANTES DO LANCE	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante
84112bdd-b7a6-4da4-b3f0-f4cf07024e4b	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Condomínio	Solicitar declaração de débitos condominiais	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	5	ANTES DO LANCE	Condomínio	Solicitar declaração de débitos condominiais
4740e3ff-e590-4f6b-b005-f548bcf7a819	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Condomínio	Verificar extras extraordinárias e cobranças futuras	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	6	ANTES DO LANCE	Condomínio	Verificar extras extraordinárias e cobranças futuras
505dd99a-d3d9-4387-9fec-33822bb2946f	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Prefeitura	Consultar IPTU e débitos municipais	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	7	ANTES DO LANCE	Prefeitura	Consultar IPTU e débitos municipais
f51971a6-3052-4426-a25e-9c4bcfe9e97e	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Prefeitura	Conferir cadastro e área do imóvel	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	8	ANTES DO LANCE	Prefeitura	Conferir cadastro e área do imóvel
11003269-30ff-44fc-981c-ac5d9dccf96e	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Tributário	Estimar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	9	ANTES DO LANCE	Tributário	Estimar ITBI
4759064c-72a9-4b51-9cc0-843a815c96f3	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Vistoria	Verificar estado físico do imóvel	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	10	ANTES DO LANCE	Vistoria	Verificar estado físico do imóvel
93bf0a05-e47f-4786-99a9-881cd472acff	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Vistoria	Estimar custo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	11	ANTES DO LANCE	Vistoria	Estimar custo da reforma
d7f406a7-2c7e-4c38-9933-600a1050885e	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Ocupação	Confirmar se o imóvel está vazio ou ocupado	\N	PENDENTE	Corretor / Advogado	\N	\N	\N	12	ANTES DO LANCE	Ocupação	Confirmar se o imóvel está vazio ou ocupado
4018a728-1b30-44a6-9e8c-7cbe62c80af8	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Financeiro	Levantar preço de mercado e preço provável de revenda	\N	PENDENTE	Corretor	\N	\N	\N	13	ANTES DO LANCE	Financeiro	Levantar preço de mercado e preço provável de revenda
3de889d4-d044-496f-8cb1-f75422eedaff	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Financeiro	Calcular investimento total projetado	\N	PENDENTE	Comprador	\N	\N	\N	14	ANTES DO LANCE	Financeiro	Calcular investimento total projetado
18a55bb2-ab65-421e-b4cd-3ae9572f9aa4	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto	\N	PENDENTE	Comprador	\N	\N	\N	15	ANTES DO LANCE	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto
f91a9024-805b-403e-ba79-47162c0f7bf6	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA	\N	PENDENTE	CAIXA / CCA	\N	\N	\N	16	ANTES DO LANCE	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA
43277b1c-5603-480d-a0da-ca28c36269cb	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Leilão	Registrar comprovante do lance vencedor	\N	PENDENTE	Comprador	\N	\N	\N	17	ARREMATAÇÃO	Leilão	Registrar comprovante do lance vencedor
35a5176e-c012-42fe-a2e1-aa952cede9e5	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Documentação	Guardar edital, termo e comunicações da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	18	ARREMATAÇÃO	Documentação	Guardar edital, termo e comunicações da arrematação
6907b81f-9ef9-49bf-9b8f-e6b8957aecbd	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Pagamento	Pagar comissão de 5% ao leiloeiro	\N	PENDENTE	Comprador	\N	\N	\N	19	ARREMATAÇÃO	Pagamento	Pagar comissão de 5% ao leiloeiro
5a5476cf-ec59-46c6-9d32-a42ba7ff39ad	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	CAIXA	Acompanhar homologação da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	20	ARREMATAÇÃO	CAIXA	Acompanhar homologação da arrematação
12ac76df-dee0-48d3-bf88-b59a582fc8e6	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento	\N	PENDENTE	Comprador	\N	\N	\N	21	ARREMATAÇÃO	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento
8300c14d-dd39-44d1-b22c-66b1406b94fd	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	CAIXA	Selecionar agência de contratação	\N	PENDENTE	Comprador	\N	\N	\N	22	PÓS-ARREMATAÇÃO	CAIXA	Selecionar agência de contratação
e2533de1-46b8-42c1-b9f9-9d74ef203fe6	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	23	PÓS-ARREMATAÇÃO	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA
85eb7f08-7cc5-478d-bffb-a85700cfbea4	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Pagamento	Emitir boleto conforme orientação da CAIXA	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	24	PÓS-ARREMATAÇÃO	Pagamento	Emitir boleto conforme orientação da CAIXA
055d0082-d780-4141-a19d-28fb1ae12854	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Pagamento	Pagar recursos próprios dentro do prazo do edital	\N	PENDENTE	Comprador	\N	\N	\N	25	PÓS-ARREMATAÇÃO	Pagamento	Pagar recursos próprios dentro do prazo do edital
23a2ffb0-2191-424a-8823-ff30fa761f06	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Documentação	Receber documentação da CAIXA	\N	PENDENTE	Corretor / CAIXA	\N	\N	\N	26	PÓS-ARREMATAÇÃO	Documentação	Receber documentação da CAIXA
7349a7c1-32ac-4724-8fe8-b192acb9ca30	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Escritura	Contratar tabelião e providenciar escritura, quando aplicável	\N	PENDENTE	Tabelião	\N	\N	\N	27	PÓS-ARREMATAÇÃO	Escritura	Contratar tabelião e providenciar escritura, quando aplicável
436c74dc-85ac-46aa-9190-e8a814c4ef64	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	ITBI	Solicitar e pagar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	28	PÓS-ARREMATAÇÃO	ITBI	Solicitar e pagar ITBI
e0776be5-7da3-444e-896d-ae84a22f99dd	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Registro	Protocolar escritura/contrato no Registro de Imóveis	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	29	PÓS-ARREMATAÇÃO	Registro	Protocolar escritura/contrato no Registro de Imóveis
cc5c624b-a6e0-4ae1-9eb0-30b352913a71	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Registro	Obter matrícula atualizada com transferência para o comprador	\N	PENDENTE	Cartório	\N	\N	\N	30	PÓS-ARREMATAÇÃO	Registro	Obter matrícula atualizada com transferência para o comprador
fa1238c0-9689-4ea0-a7fb-3039b961f82f	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Prefeitura	Atualizar proprietário no cadastro municipal	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	31	PÓS-ARREMATAÇÃO	Prefeitura	Atualizar proprietário no cadastro municipal
aa86a42f-f5fd-4326-89a5-36573d5df586	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Condomínio	Atualizar cadastro do proprietário no condomínio	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	32	PÓS-ARREMATAÇÃO	Condomínio	Atualizar cadastro do proprietário no condomínio
24401441-522d-4e21-8311-7cf35f4fb05e	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Imóvel vazio	Receber chaves e realizar vistoria inicial	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	33	PÓS-ARREMATAÇÃO	Imóvel vazio	Receber chaves e realizar vistoria inicial
76e7eb87-3a69-4c75-8268-9313cf8e040d	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel	\N	PENDENTE	Comprador	\N	\N	\N	34	POSSE	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel
8048a853-b98e-42e7-981b-53bd09eb7fa0	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Imóvel ocupado	Não realizar retirada por conta própria	\N	PENDENTE	Comprador	\N	\N	\N	35	POSSE	Imóvel ocupado	Não realizar retirada por conta própria
1c6969bb-5552-4849-b28b-2b7eb7f17e6e	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Imóvel ocupado	Analisar estratégia de desocupação com advogado	\N	PENDENTE	Advogado	\N	\N	\N	36	POSSE	Imóvel ocupado	Analisar estratégia de desocupação com advogado
f546fcdf-f824-455b-9825-4e5ae4ccd887	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada	\N	PENDENTE	Advogado	\N	\N	\N	37	POSSE	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada
9a721d89-e2c6-42b8-9d60-80e22ee0fb44	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Imóvel ocupado	Ajuizar medida judicial, se necessária	\N	PENDENTE	Advogado	\N	\N	\N	38	POSSE	Imóvel ocupado	Ajuizar medida judicial, se necessária
bfeae484-6557-4ec7-9189-278558eaab3c	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Planejamento	Elaborar orçamento e escopo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	39	REFORMA	Planejamento	Elaborar orçamento e escopo da reforma
d93143c4-9f4d-4c7c-9133-7c1ec6847b38	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Execução	Contratar mão de obra	\N	PENDENTE	Comprador	\N	\N	\N	40	REFORMA	Execução	Contratar mão de obra
ebaeeb76-cd58-41b1-8f6f-9760d71f09f0	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Execução	Executar reforma	\N	PENDENTE	Prestadores	\N	\N	\N	41	REFORMA	Execução	Executar reforma
fd7c8a56-45b6-4215-a9bc-54cc54f3611c	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Finalização	Fazer limpeza e preparação para venda	\N	PENDENTE	Prestadores	\N	\N	\N	42	REFORMA	Finalização	Fazer limpeza e preparação para venda
42568f8d-c269-4320-b0b8-dff1b1044d93	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Mercado	Atualizar avaliação de mercado após reforma	\N	PENDENTE	Corretor	\N	\N	\N	43	VENDA	Mercado	Atualizar avaliação de mercado após reforma
7ce4e331-8a80-4366-a2b9-7c485c19aabf	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Financeiro	Definir preço de anúncio e preço mínimo	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	44	VENDA	Financeiro	Definir preço de anúncio e preço mínimo
5533044b-3d1b-4fa8-9fdb-0dac219c2aa4	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Tributário	Calcular eventual ganho de capital e impostos	\N	PENDENTE	Contador	\N	\N	\N	45	VENDA	Tributário	Calcular eventual ganho de capital e impostos
2aaea34e-51ed-4944-831a-16c3b6363b0f	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Comercial	Publicar imóvel e conduzir visitas	\N	PENDENTE	Corretor	\N	\N	\N	46	VENDA	Comercial	Publicar imóvel e conduzir visitas
82542f4b-a5e2-498c-9730-48fdf314164e	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Fechamento	Vender e receber recursos	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	47	VENDA	Fechamento	Vender e receber recursos
35f0d8f8-b289-40d4-adb8-712c5d9abf96	cb575e4d-a640-4e65-8e1f-f9ba7c78100f	Fechamento	Quitar eventual financiamento e calcular lucro líquido	\N	PENDENTE	Comprador / Contador	\N	\N	\N	48	VENDA	Fechamento	Quitar eventual financiamento e calcular lucro líquido
619e358b-eb6b-416f-89f5-1cf4c0b47106	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Conferência	Conferir matrícula, endereço e áreas	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:29:16.464	\N	1	ANTES DO LANCE	Conferência	Conferir matrícula, endereço e áreas
023a2eda-8a1b-43b5-bc12-6bc368855cd4	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames	\N	CONCLUIDO	Advogado	\N	2026-10-07 17:29:23.622	\N	3	ANTES DO LANCE	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames
7fbf9b12-1d70-47c2-8148-6d3eabca1a6d	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante	\N	CONCLUIDO	Advogado	\N	2026-10-07 17:29:28.508	\N	4	ANTES DO LANCE	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante
16594422-f3ca-4938-9a38-921c514f6d3d	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Jurídico	Solicitar matrícula atualizada	\N	CONCLUIDO	Advogado	\N	2026-10-07 17:29:30.005	\N	2	ANTES DO LANCE	Jurídico	Solicitar matrícula atualizada
0717d6a7-739f-4b30-a033-f8450887c08b	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Condomínio	Verificar extras extraordinárias e cobranças futuras	\N	CONCLUIDO	Comprador / Corretor	\N	2026-10-07 17:29:36.756	\N	6	ANTES DO LANCE	Condomínio	Verificar extras extraordinárias e cobranças futuras
3d0cacb7-c9ab-48a6-a8ad-95a3d15454b4	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Prefeitura	Consultar IPTU e débitos municipais	\N	CONCLUIDO	Comprador / Despachante	\N	2026-10-07 17:29:39.264	\N	7	ANTES DO LANCE	Prefeitura	Consultar IPTU e débitos municipais
e742dde9-b656-402d-ad6e-a94b9ff0f6e0	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Prefeitura	Conferir cadastro e área do imóvel	\N	CONCLUIDO	Comprador / Despachante	\N	2026-10-07 17:29:42.424	\N	8	ANTES DO LANCE	Prefeitura	Conferir cadastro e área do imóvel
981038c7-8180-47c5-8237-e1f4183d86e3	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Tributário	Estimar ITBI	\N	CONCLUIDO	Comprador / Despachante	\N	2026-10-07 17:29:44.272	\N	9	ANTES DO LANCE	Tributário	Estimar ITBI
579744a7-400b-4d54-bb14-00fd88367536	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Vistoria	Verificar estado físico do imóvel	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	10	ANTES DO LANCE	Vistoria	Verificar estado físico do imóvel
f86382ff-1ca8-4104-afd8-6050a588b80a	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Vistoria	Estimar custo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	11	ANTES DO LANCE	Vistoria	Estimar custo da reforma
ceca40ae-206a-432a-96a9-cd812b416828	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Registro	Protocolar escritura/contrato no Registro de Imóveis	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	29	PÓS-ARREMATAÇÃO	Registro	Protocolar escritura/contrato no Registro de Imóveis
6eff3e06-d1fa-40bd-8367-9f16e30f1556	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Registro	Obter matrícula atualizada com transferência para o comprador	\N	PENDENTE	Cartório	\N	\N	\N	30	PÓS-ARREMATAÇÃO	Registro	Obter matrícula atualizada com transferência para o comprador
784b4499-0480-4bc0-82e6-d81a01075fd1	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Prefeitura	Atualizar proprietário no cadastro municipal	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	31	PÓS-ARREMATAÇÃO	Prefeitura	Atualizar proprietário no cadastro municipal
4f707cf6-789b-410b-8ddd-8ceff2c601a3	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Condomínio	Atualizar cadastro do proprietário no condomínio	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	32	PÓS-ARREMATAÇÃO	Condomínio	Atualizar cadastro do proprietário no condomínio
29193e67-7fab-4bf2-bc2c-8943230c93ce	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Planejamento	Elaborar orçamento e escopo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	39	REFORMA	Planejamento	Elaborar orçamento e escopo da reforma
a2c8e169-edcf-4140-8e2d-9661e67d17fc	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Execução	Contratar mão de obra	\N	PENDENTE	Comprador	\N	\N	\N	40	REFORMA	Execução	Contratar mão de obra
fa9d857b-73bc-436e-830d-7feb9ffe9da3	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Execução	Executar reforma	\N	PENDENTE	Prestadores	\N	\N	\N	41	REFORMA	Execução	Executar reforma
68775699-451b-4ccb-945b-c6b4fca7542b	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Financeiro	Calcular investimento total projetado	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:30:10.801	\N	14	ANTES DO LANCE	Financeiro	Calcular investimento total projetado
5a210677-cffc-4e93-8766-73bfcbd419f2	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA	\N	CONCLUIDO	CAIXA / CCA	\N	2026-10-07 17:30:19.384	\N	16	ANTES DO LANCE	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA
11e82886-f683-4f8f-914e-6591fb547ff7	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Leilão	Registrar comprovante do lance vencedor	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:30:22.917	\N	17	ARREMATAÇÃO	Leilão	Registrar comprovante do lance vencedor
f6d8f874-545b-4c6d-86e8-9b69e8c5844c	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Documentação	Guardar edital, termo e comunicações da arrematação	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:30:25.89	\N	18	ARREMATAÇÃO	Documentação	Guardar edital, termo e comunicações da arrematação
3f86da9b-2cbc-47aa-bcc1-2faf2bd15771	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Pagamento	Pagar comissão de 5% ao leiloeiro	\N	NAO_APLICAVEL	Comprador	\N	\N	\N	19	ARREMATAÇÃO	Pagamento	Pagar comissão de 5% ao leiloeiro
b8603aa4-fa18-48a9-9c5d-f53c4546f018	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	CAIXA	Acompanhar homologação da arrematação	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:30:38.051	\N	20	ARREMATAÇÃO	CAIXA	Acompanhar homologação da arrematação
abe0b1d5-534c-4b35-9e7f-c53f82f2e403	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:30:42.168	\N	21	ARREMATAÇÃO	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento
58443f34-ef1b-4f8b-9950-807f36b0c875	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	CAIXA	Selecionar agência de contratação	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:30:45.792	\N	22	PÓS-ARREMATAÇÃO	CAIXA	Selecionar agência de contratação
da639f01-482a-4673-8545-da055a47bf45	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:30:49.625	\N	23	PÓS-ARREMATAÇÃO	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA
a9c5413d-cacd-4e3e-970c-de8afdc9ae8c	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Pagamento	Emitir boleto conforme orientação da CAIXA	\N	CONCLUIDO	Comprador / Corretor	\N	2026-10-07 17:30:53.061	\N	24	PÓS-ARREMATAÇÃO	Pagamento	Emitir boleto conforme orientação da CAIXA
b432e763-ac69-4617-a19e-7b924f9e7d58	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Pagamento	Pagar recursos próprios dentro do prazo do edital	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:30:56.178	\N	25	PÓS-ARREMATAÇÃO	Pagamento	Pagar recursos próprios dentro do prazo do edital
7532c980-4a39-4085-ad20-79c4910c6542	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Documentação	Receber documentação da CAIXA	\N	CONCLUIDO	Corretor / CAIXA	\N	2026-10-07 17:31:07.504	\N	26	PÓS-ARREMATAÇÃO	Documentação	Receber documentação da CAIXA
d5a6bece-79ea-4b4f-8b02-f46cfb827344	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Escritura	Contratar tabelião e providenciar escritura, quando aplicável	\N	CONCLUIDO	Tabelião	\N	2026-10-07 17:31:08.893	\N	27	PÓS-ARREMATAÇÃO	Escritura	Contratar tabelião e providenciar escritura, quando aplicável
48ce5f9b-6e2c-4bad-8c76-2baf32c5687d	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	ITBI	Solicitar e pagar ITBI	\N	CONCLUIDO	Comprador / Despachante	\N	2026-10-07 17:31:10.534	\N	28	PÓS-ARREMATAÇÃO	ITBI	Solicitar e pagar ITBI
ee2e7af1-61c4-4b7c-9c4d-2136204d7a46	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Ocupação	Confirmar se o imóvel está vazio ou ocupado	\N	CONCLUIDO	Corretor / Advogado	\N	2026-10-07 17:34:06.252	\N	12	ANTES DO LANCE	Ocupação	Confirmar se o imóvel está vazio ou ocupado
a5069539-272b-4b67-a864-ad8736cd419b	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Imóvel vazio	Receber chaves e realizar vistoria inicial	\N	CONCLUIDO	Comprador / Corretor	\N	2026-10-26 16:48:51.554	\N	33	PÓS-ARREMATAÇÃO	Imóvel vazio	Receber chaves e realizar vistoria inicial
0360addf-0838-4ae0-8bdb-af8c3f20cc77	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel	\N	CONCLUIDO	Comprador	\N	2026-10-26 16:48:54.621	\N	34	POSSE	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel
24745806-340e-44de-8186-000f1001cc98	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Imóvel ocupado	Não realizar retirada por conta própria	\N	NAO_APLICAVEL	Comprador	\N	\N	\N	35	POSSE	Imóvel ocupado	Não realizar retirada por conta própria
6c1b082f-bb32-408c-b709-97639e2809c9	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Imóvel ocupado	Analisar estratégia de desocupação com advogado	\N	NAO_APLICAVEL	Advogado	\N	\N	\N	36	POSSE	Imóvel ocupado	Analisar estratégia de desocupação com advogado
6cb8262c-1a1e-4e09-acf6-f83e8677e1fd	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada	\N	NAO_APLICAVEL	Advogado	\N	\N	\N	37	POSSE	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada
09df3005-4246-4319-aae3-3f378ff38370	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Imóvel ocupado	Ajuizar medida judicial, se necessária	\N	NAO_APLICAVEL	Advogado	\N	\N	\N	38	POSSE	Imóvel ocupado	Ajuizar medida judicial, se necessária
9f4f1da3-be1e-4b0a-96fb-a8ab4c5a768d	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Finalização	Fazer limpeza e preparação para venda	\N	PENDENTE	Prestadores	\N	\N	\N	42	REFORMA	Finalização	Fazer limpeza e preparação para venda
afe22fee-cb4a-4098-a330-616f48cc2fd0	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Mercado	Atualizar avaliação de mercado após reforma	\N	PENDENTE	Corretor	\N	\N	\N	43	VENDA	Mercado	Atualizar avaliação de mercado após reforma
3845102b-9960-4e1e-8b4f-b82f6a453800	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Financeiro	Definir preço de anúncio e preço mínimo	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	44	VENDA	Financeiro	Definir preço de anúncio e preço mínimo
ec03381e-6151-4659-b686-d878d2464e97	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Tributário	Calcular eventual ganho de capital e impostos	\N	PENDENTE	Contador	\N	\N	\N	45	VENDA	Tributário	Calcular eventual ganho de capital e impostos
30751f34-9e7e-423a-95de-9416b9d2eeec	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Comercial	Publicar imóvel e conduzir visitas	\N	PENDENTE	Corretor	\N	\N	\N	46	VENDA	Comercial	Publicar imóvel e conduzir visitas
c7ecce91-8edf-4cc0-a6d5-915454e46b01	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Fechamento	Vender e receber recursos	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	47	VENDA	Fechamento	Vender e receber recursos
32abd5a3-83a3-4895-b50b-9fcd327921da	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Fechamento	Quitar eventual financiamento e calcular lucro líquido	\N	PENDENTE	Comprador / Contador	\N	\N	\N	48	VENDA	Fechamento	Quitar eventual financiamento e calcular lucro líquido
78862d78-6505-4318-a084-c258a273bec2	f028e53a-a652-4e14-9eab-9abea5396f7e	Conferência	Conferir número do imóvel CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	0	ANTES DO LANCE	Conferência	Conferir número do imóvel CAIXA
de177493-be24-48be-8861-371c0dd870dd	f028e53a-a652-4e14-9eab-9abea5396f7e	Conferência	Conferir matrícula, endereço e áreas	\N	PENDENTE	Comprador	\N	\N	\N	1	ANTES DO LANCE	Conferência	Conferir matrícula, endereço e áreas
2e07b9ee-4340-4767-b656-846ab56db381	f028e53a-a652-4e14-9eab-9abea5396f7e	Jurídico	Solicitar matrícula atualizada	\N	PENDENTE	Advogado	\N	\N	\N	2	ANTES DO LANCE	Jurídico	Solicitar matrícula atualizada
d0158972-a986-4c27-8836-9ddea3c50b0c	f028e53a-a652-4e14-9eab-9abea5396f7e	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames	\N	PENDENTE	Advogado	\N	\N	\N	3	ANTES DO LANCE	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames
7e492b5d-823c-4ecf-ab63-9f33270cabe7	f028e53a-a652-4e14-9eab-9abea5396f7e	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante	\N	PENDENTE	Advogado	\N	\N	\N	4	ANTES DO LANCE	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante
0826ea4e-e72c-4e4b-8205-a1e6c389ecce	f028e53a-a652-4e14-9eab-9abea5396f7e	Condomínio	Solicitar declaração de débitos condominiais	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	5	ANTES DO LANCE	Condomínio	Solicitar declaração de débitos condominiais
ec47b5e8-1347-4e6d-b920-31d8993de829	f028e53a-a652-4e14-9eab-9abea5396f7e	Condomínio	Verificar extras extraordinárias e cobranças futuras	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	6	ANTES DO LANCE	Condomínio	Verificar extras extraordinárias e cobranças futuras
ac40924e-b3f4-42b0-821f-ee89eb05754f	f028e53a-a652-4e14-9eab-9abea5396f7e	Prefeitura	Consultar IPTU e débitos municipais	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	7	ANTES DO LANCE	Prefeitura	Consultar IPTU e débitos municipais
a6158407-f1ea-4ac8-9d84-bfadaab1bbda	f028e53a-a652-4e14-9eab-9abea5396f7e	Prefeitura	Conferir cadastro e área do imóvel	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	8	ANTES DO LANCE	Prefeitura	Conferir cadastro e área do imóvel
478e8a63-278f-4867-bc91-629c83c27245	f028e53a-a652-4e14-9eab-9abea5396f7e	Tributário	Estimar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	9	ANTES DO LANCE	Tributário	Estimar ITBI
f3165423-a96d-4b49-b73c-e338683b9ad5	f028e53a-a652-4e14-9eab-9abea5396f7e	Vistoria	Verificar estado físico do imóvel	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	10	ANTES DO LANCE	Vistoria	Verificar estado físico do imóvel
60a0b269-dd62-4889-af4d-afd216f42f5f	f028e53a-a652-4e14-9eab-9abea5396f7e	Vistoria	Estimar custo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	11	ANTES DO LANCE	Vistoria	Estimar custo da reforma
e132fd88-16b3-43c8-b525-a85d3ada3072	f028e53a-a652-4e14-9eab-9abea5396f7e	Ocupação	Confirmar se o imóvel está vazio ou ocupado	\N	PENDENTE	Corretor / Advogado	\N	\N	\N	12	ANTES DO LANCE	Ocupação	Confirmar se o imóvel está vazio ou ocupado
b7d4e2e4-982c-4b0c-a5ed-406c6240d574	f028e53a-a652-4e14-9eab-9abea5396f7e	Financeiro	Levantar preço de mercado e preço provável de revenda	\N	PENDENTE	Corretor	\N	\N	\N	13	ANTES DO LANCE	Financeiro	Levantar preço de mercado e preço provável de revenda
000c3971-9ae2-4b3d-aee1-63643dd50607	f028e53a-a652-4e14-9eab-9abea5396f7e	Financeiro	Calcular investimento total projetado	\N	PENDENTE	Comprador	\N	\N	\N	14	ANTES DO LANCE	Financeiro	Calcular investimento total projetado
548af57e-197c-43ca-8a65-ee2f49659b37	f028e53a-a652-4e14-9eab-9abea5396f7e	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto	\N	PENDENTE	Comprador	\N	\N	\N	15	ANTES DO LANCE	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto
61765f6b-0e4b-4de7-b1ea-f0605a0ae4c1	f028e53a-a652-4e14-9eab-9abea5396f7e	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA	\N	PENDENTE	CAIXA / CCA	\N	\N	\N	16	ANTES DO LANCE	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA
059710e8-74a5-4f24-9bec-8bf345aeaae4	f028e53a-a652-4e14-9eab-9abea5396f7e	Leilão	Registrar comprovante do lance vencedor	\N	PENDENTE	Comprador	\N	\N	\N	17	ARREMATAÇÃO	Leilão	Registrar comprovante do lance vencedor
00c8647d-ed21-4527-a278-0f40561c2f68	f028e53a-a652-4e14-9eab-9abea5396f7e	Documentação	Guardar edital, termo e comunicações da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	18	ARREMATAÇÃO	Documentação	Guardar edital, termo e comunicações da arrematação
b9eb9dc4-554d-480b-978b-13d10835477d	f028e53a-a652-4e14-9eab-9abea5396f7e	Pagamento	Pagar comissão de 5% ao leiloeiro	\N	PENDENTE	Comprador	\N	\N	\N	19	ARREMATAÇÃO	Pagamento	Pagar comissão de 5% ao leiloeiro
64564f3a-45bb-483e-9ecb-f0e248bb6b1d	f028e53a-a652-4e14-9eab-9abea5396f7e	CAIXA	Acompanhar homologação da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	20	ARREMATAÇÃO	CAIXA	Acompanhar homologação da arrematação
9a10abdb-df35-4496-95ee-69eacbe80f62	f028e53a-a652-4e14-9eab-9abea5396f7e	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento	\N	PENDENTE	Comprador	\N	\N	\N	21	ARREMATAÇÃO	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento
23f12eb9-5390-4717-a1c6-df2cc777ce6b	f028e53a-a652-4e14-9eab-9abea5396f7e	CAIXA	Selecionar agência de contratação	\N	PENDENTE	Comprador	\N	\N	\N	22	PÓS-ARREMATAÇÃO	CAIXA	Selecionar agência de contratação
91e96f21-62ff-4586-8c3c-22b2844d106c	f028e53a-a652-4e14-9eab-9abea5396f7e	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	23	PÓS-ARREMATAÇÃO	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA
1a8c3efa-4ce3-4828-a212-c38b0d0386a1	f028e53a-a652-4e14-9eab-9abea5396f7e	Pagamento	Emitir boleto conforme orientação da CAIXA	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	24	PÓS-ARREMATAÇÃO	Pagamento	Emitir boleto conforme orientação da CAIXA
d64f5a7e-3a6b-48db-a449-4ca1ae3cd3f7	f028e53a-a652-4e14-9eab-9abea5396f7e	Pagamento	Pagar recursos próprios dentro do prazo do edital	\N	PENDENTE	Comprador	\N	\N	\N	25	PÓS-ARREMATAÇÃO	Pagamento	Pagar recursos próprios dentro do prazo do edital
bc3b41f3-d89d-427e-a0aa-b7e2b920e287	f028e53a-a652-4e14-9eab-9abea5396f7e	Documentação	Receber documentação da CAIXA	\N	PENDENTE	Corretor / CAIXA	\N	\N	\N	26	PÓS-ARREMATAÇÃO	Documentação	Receber documentação da CAIXA
d670a0f3-3ae5-43cd-b14a-90ad5ab43cb8	f028e53a-a652-4e14-9eab-9abea5396f7e	Escritura	Contratar tabelião e providenciar escritura, quando aplicável	\N	PENDENTE	Tabelião	\N	\N	\N	27	PÓS-ARREMATAÇÃO	Escritura	Contratar tabelião e providenciar escritura, quando aplicável
bf79b925-bddd-47ee-a674-4058b2dfce51	f028e53a-a652-4e14-9eab-9abea5396f7e	ITBI	Solicitar e pagar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	28	PÓS-ARREMATAÇÃO	ITBI	Solicitar e pagar ITBI
64a316b1-3319-4fc2-aa5b-320661bdc4be	f028e53a-a652-4e14-9eab-9abea5396f7e	Registro	Protocolar escritura/contrato no Registro de Imóveis	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	29	PÓS-ARREMATAÇÃO	Registro	Protocolar escritura/contrato no Registro de Imóveis
5c970ef2-5153-4cd3-97ec-cf345f43b531	f028e53a-a652-4e14-9eab-9abea5396f7e	Registro	Obter matrícula atualizada com transferência para o comprador	\N	PENDENTE	Cartório	\N	\N	\N	30	PÓS-ARREMATAÇÃO	Registro	Obter matrícula atualizada com transferência para o comprador
81ec8b2f-28e3-4806-af07-e2ba9a9174c1	f028e53a-a652-4e14-9eab-9abea5396f7e	Prefeitura	Atualizar proprietário no cadastro municipal	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	31	PÓS-ARREMATAÇÃO	Prefeitura	Atualizar proprietário no cadastro municipal
66bd594d-2248-4e0a-b469-29cf7bf491c7	f028e53a-a652-4e14-9eab-9abea5396f7e	Condomínio	Atualizar cadastro do proprietário no condomínio	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	32	PÓS-ARREMATAÇÃO	Condomínio	Atualizar cadastro do proprietário no condomínio
33582f32-15a0-4b77-be4a-70f9ed5d0559	f028e53a-a652-4e14-9eab-9abea5396f7e	Imóvel vazio	Receber chaves e realizar vistoria inicial	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	33	PÓS-ARREMATAÇÃO	Imóvel vazio	Receber chaves e realizar vistoria inicial
2d8c7892-e4df-4e48-ad06-c83008c73118	f028e53a-a652-4e14-9eab-9abea5396f7e	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel	\N	PENDENTE	Comprador	\N	\N	\N	34	POSSE	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel
d151aecc-7003-4978-adbf-ed62eb10a490	f028e53a-a652-4e14-9eab-9abea5396f7e	Imóvel ocupado	Não realizar retirada por conta própria	\N	PENDENTE	Comprador	\N	\N	\N	35	POSSE	Imóvel ocupado	Não realizar retirada por conta própria
f5b237ee-1a2f-497e-80ed-0d94f3bb2ed8	f028e53a-a652-4e14-9eab-9abea5396f7e	Imóvel ocupado	Analisar estratégia de desocupação com advogado	\N	PENDENTE	Advogado	\N	\N	\N	36	POSSE	Imóvel ocupado	Analisar estratégia de desocupação com advogado
d935ba39-871b-4347-a11b-21e09a845952	f028e53a-a652-4e14-9eab-9abea5396f7e	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada	\N	PENDENTE	Advogado	\N	\N	\N	37	POSSE	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada
acbe8197-e87d-4361-8884-efd1236362c6	f028e53a-a652-4e14-9eab-9abea5396f7e	Imóvel ocupado	Ajuizar medida judicial, se necessária	\N	PENDENTE	Advogado	\N	\N	\N	38	POSSE	Imóvel ocupado	Ajuizar medida judicial, se necessária
863c5bbc-cf1a-405f-9c70-86ee85c46d9a	f028e53a-a652-4e14-9eab-9abea5396f7e	Planejamento	Elaborar orçamento e escopo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	39	REFORMA	Planejamento	Elaborar orçamento e escopo da reforma
85c1fbda-09ed-43c7-8959-9e30d47f3dfc	f028e53a-a652-4e14-9eab-9abea5396f7e	Execução	Contratar mão de obra	\N	PENDENTE	Comprador	\N	\N	\N	40	REFORMA	Execução	Contratar mão de obra
042d9292-e312-4547-bae6-d827ec3fe2f1	f028e53a-a652-4e14-9eab-9abea5396f7e	Execução	Executar reforma	\N	PENDENTE	Prestadores	\N	\N	\N	41	REFORMA	Execução	Executar reforma
6cc30f48-7afd-4620-bb2a-51f656383d0c	f028e53a-a652-4e14-9eab-9abea5396f7e	Finalização	Fazer limpeza e preparação para venda	\N	PENDENTE	Prestadores	\N	\N	\N	42	REFORMA	Finalização	Fazer limpeza e preparação para venda
d90a2c2a-abaf-47d2-9fbb-9cf928bb667b	f028e53a-a652-4e14-9eab-9abea5396f7e	Mercado	Atualizar avaliação de mercado após reforma	\N	PENDENTE	Corretor	\N	\N	\N	43	VENDA	Mercado	Atualizar avaliação de mercado após reforma
8d8a3bb3-bdd6-4d45-808d-52cc903e740f	f028e53a-a652-4e14-9eab-9abea5396f7e	Financeiro	Definir preço de anúncio e preço mínimo	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	44	VENDA	Financeiro	Definir preço de anúncio e preço mínimo
6522b704-0090-4d6c-b634-ee137a371534	f028e53a-a652-4e14-9eab-9abea5396f7e	Tributário	Calcular eventual ganho de capital e impostos	\N	PENDENTE	Contador	\N	\N	\N	45	VENDA	Tributário	Calcular eventual ganho de capital e impostos
c4b087cc-ab69-4a61-8e74-aedb68191876	f028e53a-a652-4e14-9eab-9abea5396f7e	Comercial	Publicar imóvel e conduzir visitas	\N	PENDENTE	Corretor	\N	\N	\N	46	VENDA	Comercial	Publicar imóvel e conduzir visitas
eff5b7de-9fc0-4855-83b5-d399c6f5f70e	f028e53a-a652-4e14-9eab-9abea5396f7e	Fechamento	Vender e receber recursos	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	47	VENDA	Fechamento	Vender e receber recursos
b20b55e6-864c-46e1-a619-b26151f83982	f028e53a-a652-4e14-9eab-9abea5396f7e	Fechamento	Quitar eventual financiamento e calcular lucro líquido	\N	PENDENTE	Comprador / Contador	\N	\N	\N	48	VENDA	Fechamento	Quitar eventual financiamento e calcular lucro líquido
d693f2d7-0915-4681-be44-71df3fdc73cb	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Conferência	Conferir número do imóvel CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	0	ANTES DO LANCE	Conferência	Conferir número do imóvel CAIXA
460793fa-0770-48d9-acd7-e3c914798825	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Conferência	Conferir matrícula, endereço e áreas	\N	PENDENTE	Comprador	\N	\N	\N	1	ANTES DO LANCE	Conferência	Conferir matrícula, endereço e áreas
c64a0be9-e8ef-4542-bede-9915e4d71758	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Jurídico	Solicitar matrícula atualizada	\N	PENDENTE	Advogado	\N	\N	\N	2	ANTES DO LANCE	Jurídico	Solicitar matrícula atualizada
5db70b9c-e95a-49d8-b10b-c1e6b731989c	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames	\N	PENDENTE	Advogado	\N	\N	\N	3	ANTES DO LANCE	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames
f58c7813-519b-43ca-91b5-d5a21d342062	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante	\N	PENDENTE	Advogado	\N	\N	\N	4	ANTES DO LANCE	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante
904e1e73-5805-4246-933c-537999805684	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Condomínio	Solicitar declaração de débitos condominiais	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	5	ANTES DO LANCE	Condomínio	Solicitar declaração de débitos condominiais
7482555d-638a-49f3-9b89-be68a74e0b7e	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Condomínio	Verificar extras extraordinárias e cobranças futuras	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	6	ANTES DO LANCE	Condomínio	Verificar extras extraordinárias e cobranças futuras
020bebbf-55d4-44ad-ab7c-b9a7e5ef90f8	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Prefeitura	Consultar IPTU e débitos municipais	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	7	ANTES DO LANCE	Prefeitura	Consultar IPTU e débitos municipais
6cd68f57-86e9-4711-9c27-1257c86e7695	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Prefeitura	Conferir cadastro e área do imóvel	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	8	ANTES DO LANCE	Prefeitura	Conferir cadastro e área do imóvel
0bcb1895-b401-4ff8-8eef-7b34a4455ac1	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Tributário	Estimar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	9	ANTES DO LANCE	Tributário	Estimar ITBI
dabb411c-d048-4e75-8adc-a9a4276cb747	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Vistoria	Verificar estado físico do imóvel	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	10	ANTES DO LANCE	Vistoria	Verificar estado físico do imóvel
18afe523-1578-49da-aaff-e9b59ce6ce9f	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Vistoria	Estimar custo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	11	ANTES DO LANCE	Vistoria	Estimar custo da reforma
008c3db2-9228-44fe-ab95-09f50c6cbbc7	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Ocupação	Confirmar se o imóvel está vazio ou ocupado	\N	PENDENTE	Corretor / Advogado	\N	\N	\N	12	ANTES DO LANCE	Ocupação	Confirmar se o imóvel está vazio ou ocupado
2e3bd812-2379-4f0c-897b-90d4e4cfa537	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Financeiro	Levantar preço de mercado e preço provável de revenda	\N	PENDENTE	Corretor	\N	\N	\N	13	ANTES DO LANCE	Financeiro	Levantar preço de mercado e preço provável de revenda
dde4778f-406d-4636-812f-eb1a47587425	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Financeiro	Calcular investimento total projetado	\N	PENDENTE	Comprador	\N	\N	\N	14	ANTES DO LANCE	Financeiro	Calcular investimento total projetado
ccacf4b1-b83d-4a10-a456-3157ab31255c	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto	\N	PENDENTE	Comprador	\N	\N	\N	15	ANTES DO LANCE	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto
88b2de56-4b75-4649-8174-9107d78146e1	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA	\N	PENDENTE	CAIXA / CCA	\N	\N	\N	16	ANTES DO LANCE	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA
6dd6299b-d6a3-4e81-a295-b0755ce262f1	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Leilão	Registrar comprovante do lance vencedor	\N	PENDENTE	Comprador	\N	\N	\N	17	ARREMATAÇÃO	Leilão	Registrar comprovante do lance vencedor
440a07c8-d9ce-4a80-aea0-dfaed0702212	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Documentação	Guardar edital, termo e comunicações da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	18	ARREMATAÇÃO	Documentação	Guardar edital, termo e comunicações da arrematação
97b06db5-4134-4c52-a249-c2ca365847c1	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Pagamento	Pagar comissão de 5% ao leiloeiro	\N	PENDENTE	Comprador	\N	\N	\N	19	ARREMATAÇÃO	Pagamento	Pagar comissão de 5% ao leiloeiro
7b2ce614-725c-4e92-9262-0067c25a1dfd	1570fc1b-9651-4072-93d2-21e5cde1c8c0	CAIXA	Acompanhar homologação da arrematação	\N	PENDENTE	Comprador	\N	\N	\N	20	ARREMATAÇÃO	CAIXA	Acompanhar homologação da arrematação
803df78a-4725-4370-8551-b530fe4ac2d5	1570fc1b-9651-4072-93d2-21e5cde1c8c0	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento	\N	PENDENTE	Comprador	\N	\N	\N	21	ARREMATAÇÃO	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento
019cacb9-7818-48fe-945f-13c3eee466e2	1570fc1b-9651-4072-93d2-21e5cde1c8c0	CAIXA	Selecionar agência de contratação	\N	PENDENTE	Comprador	\N	\N	\N	22	PÓS-ARREMATAÇÃO	CAIXA	Selecionar agência de contratação
fc653ae5-a16d-46ab-bfcb-b2d244218880	1570fc1b-9651-4072-93d2-21e5cde1c8c0	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA	\N	PENDENTE	Comprador	\N	\N	\N	23	PÓS-ARREMATAÇÃO	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA
48c2622f-c565-44ae-96a5-54b7d9f5150b	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Pagamento	Emitir boleto conforme orientação da CAIXA	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	24	PÓS-ARREMATAÇÃO	Pagamento	Emitir boleto conforme orientação da CAIXA
db087e37-a2ec-4186-9370-debc3d0211df	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Pagamento	Pagar recursos próprios dentro do prazo do edital	\N	PENDENTE	Comprador	\N	\N	\N	25	PÓS-ARREMATAÇÃO	Pagamento	Pagar recursos próprios dentro do prazo do edital
60c27aa0-620d-4c79-90f0-69faf9ec5028	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Documentação	Receber documentação da CAIXA	\N	PENDENTE	Corretor / CAIXA	\N	\N	\N	26	PÓS-ARREMATAÇÃO	Documentação	Receber documentação da CAIXA
f00027fe-6550-440b-81e2-546aa34d72cc	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Escritura	Contratar tabelião e providenciar escritura, quando aplicável	\N	PENDENTE	Tabelião	\N	\N	\N	27	PÓS-ARREMATAÇÃO	Escritura	Contratar tabelião e providenciar escritura, quando aplicável
8f883e50-bbca-4108-b32a-12d39145f0d6	1570fc1b-9651-4072-93d2-21e5cde1c8c0	ITBI	Solicitar e pagar ITBI	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	28	PÓS-ARREMATAÇÃO	ITBI	Solicitar e pagar ITBI
1d023dfb-2dbb-4c29-9a96-d42b2d4c6d42	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Registro	Protocolar escritura/contrato no Registro de Imóveis	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	29	PÓS-ARREMATAÇÃO	Registro	Protocolar escritura/contrato no Registro de Imóveis
2ec2bb95-d158-4b16-ae77-d594ccdf4e29	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Registro	Obter matrícula atualizada com transferência para o comprador	\N	PENDENTE	Cartório	\N	\N	\N	30	PÓS-ARREMATAÇÃO	Registro	Obter matrícula atualizada com transferência para o comprador
e272596a-82f7-494c-a762-0146e0c73104	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Prefeitura	Atualizar proprietário no cadastro municipal	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	31	PÓS-ARREMATAÇÃO	Prefeitura	Atualizar proprietário no cadastro municipal
6b1153f6-a15e-4a67-96dc-18e0771daee3	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Condomínio	Atualizar cadastro do proprietário no condomínio	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	32	PÓS-ARREMATAÇÃO	Condomínio	Atualizar cadastro do proprietário no condomínio
aa3fda66-3854-47a5-87ab-e94a5c892e9b	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Imóvel vazio	Receber chaves e realizar vistoria inicial	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	33	PÓS-ARREMATAÇÃO	Imóvel vazio	Receber chaves e realizar vistoria inicial
beaab8d1-6ab7-4924-9c0b-72a9da3c5dc3	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel	\N	PENDENTE	Comprador	\N	\N	\N	34	POSSE	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel
61ed1ea9-41d3-4adb-aba8-2b76258fbaf0	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Imóvel ocupado	Não realizar retirada por conta própria	\N	PENDENTE	Comprador	\N	\N	\N	35	POSSE	Imóvel ocupado	Não realizar retirada por conta própria
879a734e-93cd-4307-a7b6-df21fd84d06e	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Imóvel ocupado	Analisar estratégia de desocupação com advogado	\N	PENDENTE	Advogado	\N	\N	\N	36	POSSE	Imóvel ocupado	Analisar estratégia de desocupação com advogado
443eb6b4-342d-4ecf-96f0-f4deb2faa247	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada	\N	PENDENTE	Advogado	\N	\N	\N	37	POSSE	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada
c7346997-b885-4ff7-acd7-6f7fb3ef39f5	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Imóvel ocupado	Ajuizar medida judicial, se necessária	\N	PENDENTE	Advogado	\N	\N	\N	38	POSSE	Imóvel ocupado	Ajuizar medida judicial, se necessária
612278ff-6164-45c5-a35c-385f54f3565b	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Planejamento	Elaborar orçamento e escopo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	39	REFORMA	Planejamento	Elaborar orçamento e escopo da reforma
dba066f4-1cda-4f31-ab6d-7a913aacde4e	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Execução	Contratar mão de obra	\N	PENDENTE	Comprador	\N	\N	\N	40	REFORMA	Execução	Contratar mão de obra
7045d161-a630-4055-a5dd-f312392d79d5	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Execução	Executar reforma	\N	PENDENTE	Prestadores	\N	\N	\N	41	REFORMA	Execução	Executar reforma
fee648fe-7713-4ea3-83fa-ebe1bd51aacc	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Finalização	Fazer limpeza e preparação para venda	\N	PENDENTE	Prestadores	\N	\N	\N	42	REFORMA	Finalização	Fazer limpeza e preparação para venda
37ea6c4e-d976-459a-a1ba-9b2053617aa0	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Mercado	Atualizar avaliação de mercado após reforma	\N	PENDENTE	Corretor	\N	\N	\N	43	VENDA	Mercado	Atualizar avaliação de mercado após reforma
7bd77b43-14fb-4cd4-b29d-977175febe2d	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Financeiro	Definir preço de anúncio e preço mínimo	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	44	VENDA	Financeiro	Definir preço de anúncio e preço mínimo
6adda469-3192-4757-85be-76c92aa3b56e	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Tributário	Calcular eventual ganho de capital e impostos	\N	PENDENTE	Contador	\N	\N	\N	45	VENDA	Tributário	Calcular eventual ganho de capital e impostos
1c4648c0-ce7e-46d9-9714-88b1e58d05d5	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Comercial	Publicar imóvel e conduzir visitas	\N	PENDENTE	Corretor	\N	\N	\N	46	VENDA	Comercial	Publicar imóvel e conduzir visitas
dcaf23c5-3b45-49af-b8a0-a1110fc371a8	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Fechamento	Vender e receber recursos	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	47	VENDA	Fechamento	Vender e receber recursos
5902300d-648d-432b-859c-fd7ac49f4ecc	1570fc1b-9651-4072-93d2-21e5cde1c8c0	Fechamento	Quitar eventual financiamento e calcular lucro líquido	\N	PENDENTE	Comprador / Contador	\N	\N	\N	48	VENDA	Fechamento	Quitar eventual financiamento e calcular lucro líquido
c9644623-2fbb-469b-9740-1b4e28759e93	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Imóvel	Fotografar o imóvel	\N	PENDENTE	Comprador	\N	\N	\N	49	POSSE	Imóvel	Fotografar o imóvel
daa201cb-9756-4748-b2b8-a60077454a3a	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Serviços	Atualizar cadastro de água	\N	PENDENTE	Comprador	\N	\N	\N	50	POSSE	Serviços	Atualizar cadastro de água
fdad79f0-d35d-4237-aed7-a481b513c896	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Serviços	Atualizar cadastro de energia	\N	PENDENTE	Comprador	\N	\N	\N	51	POSSE	Serviços	Atualizar cadastro de energia
8a973d8a-5f53-4421-94d0-ebd285a8e91c	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Encargos	Verificar débitos de condomínio	\N	PENDENTE	Comprador	\N	\N	\N	52	POSSE	Encargos	Verificar débitos de condomínio
ec526971-cd47-4ff6-b73f-77518b406f5a	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Encargos	Verificar débitos de IPTU	\N	PENDENTE	Comprador	\N	\N	\N	53	POSSE	Encargos	Verificar débitos de IPTU
1938b3d4-bb53-4d08-9812-aff819d181ec	8d1846fd-f365-48c0-8da0-c22b567d7805	Vistoria	Verificar estado físico do imóvel	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	10	ANTES DO LANCE	Vistoria	Verificar estado físico do imóvel
312ab68e-789f-44ef-b670-7cb71d9466d6	8d1846fd-f365-48c0-8da0-c22b567d7805	Vistoria	Estimar custo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	11	ANTES DO LANCE	Vistoria	Estimar custo da reforma
fca560fd-167f-4b05-b0d8-31763c8422ea	8d1846fd-f365-48c0-8da0-c22b567d7805	Conferência	Conferir matrícula, endereço e áreas	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:31:45.647	\N	1	ANTES DO LANCE	Conferência	Conferir matrícula, endereço e áreas
076a166f-ee39-4a11-be3e-64473b326887	8d1846fd-f365-48c0-8da0-c22b567d7805	Jurídico	Solicitar matrícula atualizada	\N	CONCLUIDO	Advogado	\N	2026-10-07 17:31:58.606	\N	2	ANTES DO LANCE	Jurídico	Solicitar matrícula atualizada
5ca3cd7f-6a91-4196-aa5d-fc69bfd0383f	8d1846fd-f365-48c0-8da0-c22b567d7805	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames	\N	CONCLUIDO	Advogado	\N	2026-10-07 17:31:59.65	\N	3	ANTES DO LANCE	Jurídico	Verificar penhoras, hipotecas, indisponibilidades e gravames
19272887-7e71-42b0-a586-0bfc790a88f1	8d1846fd-f365-48c0-8da0-c22b567d7805	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante	\N	CONCLUIDO	Advogado	\N	2026-10-07 17:32:00.931	\N	4	ANTES DO LANCE	Jurídico	Pesquisar processos relacionados ao imóvel e ocupante
8b3cb8cd-c148-409b-831a-b931132b70c3	8d1846fd-f365-48c0-8da0-c22b567d7805	Condomínio	Solicitar declaração de débitos condominiais	\N	CONCLUIDO	Comprador / Corretor	\N	2026-10-07 17:32:04.639	\N	5	ANTES DO LANCE	Condomínio	Solicitar declaração de débitos condominiais
0f83a493-671b-44b9-92b9-581d0ac2d147	8d1846fd-f365-48c0-8da0-c22b567d7805	Condomínio	Verificar extras extraordinárias e cobranças futuras	\N	CONCLUIDO	Comprador / Corretor	\N	2026-10-07 17:32:05.918	\N	6	ANTES DO LANCE	Condomínio	Verificar extras extraordinárias e cobranças futuras
f9e8e268-7650-4839-947f-e2b4890a5443	8d1846fd-f365-48c0-8da0-c22b567d7805	Prefeitura	Consultar IPTU e débitos municipais	\N	CONCLUIDO	Comprador / Despachante	\N	2026-10-07 17:32:07.712	\N	7	ANTES DO LANCE	Prefeitura	Consultar IPTU e débitos municipais
7c892d5a-512b-4944-a881-a744e8c237af	8d1846fd-f365-48c0-8da0-c22b567d7805	Prefeitura	Conferir cadastro e área do imóvel	\N	CONCLUIDO	Comprador / Despachante	\N	2026-10-07 17:32:09.142	\N	8	ANTES DO LANCE	Prefeitura	Conferir cadastro e área do imóvel
4e25f54e-abcf-4867-8cc9-b2adb9fbe902	8d1846fd-f365-48c0-8da0-c22b567d7805	Tributário	Estimar ITBI	\N	CONCLUIDO	Comprador / Despachante	\N	2026-10-07 17:32:11.305	\N	9	ANTES DO LANCE	Tributário	Estimar ITBI
2aad742f-0627-4841-a4a2-43d42f4ee057	8d1846fd-f365-48c0-8da0-c22b567d7805	Ocupação	Confirmar se o imóvel está vazio ou ocupado	\N	CONCLUIDO	Corretor / Advogado	\N	2026-10-07 17:32:18.821	\N	12	ANTES DO LANCE	Ocupação	Confirmar se o imóvel está vazio ou ocupado
341a2376-4a88-47cc-b725-d9b1f821ed18	8d1846fd-f365-48c0-8da0-c22b567d7805	Financeiro	Levantar preço de mercado e preço provável de revenda	\N	CONCLUIDO	Corretor	\N	2026-10-07 17:32:22.505	\N	13	ANTES DO LANCE	Financeiro	Levantar preço de mercado e preço provável de revenda
41552b26-4997-40b4-9663-ad3dde6165ee	8d1846fd-f365-48c0-8da0-c22b567d7805	Condomínio	Atualizar cadastro do proprietário no condomínio	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	32	PÓS-ARREMATAÇÃO	Condomínio	Atualizar cadastro do proprietário no condomínio
4b187ec5-7d60-4593-98f0-279266f67443	8d1846fd-f365-48c0-8da0-c22b567d7805	Imóvel vazio	Receber chaves e realizar vistoria inicial	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	33	PÓS-ARREMATAÇÃO	Imóvel vazio	Receber chaves e realizar vistoria inicial
a8a3a101-6057-4206-a2cf-8ad169d5d7da	8d1846fd-f365-48c0-8da0-c22b567d7805	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel	\N	PENDENTE	Comprador	\N	\N	\N	34	POSSE	Imóvel vazio	Trocar fechaduras e assumir controle do imóvel
c8feefc4-e32b-4923-abdf-a665f57efe51	8d1846fd-f365-48c0-8da0-c22b567d7805	Imóvel	Fotografar o imóvel	\N	PENDENTE	Comprador	\N	\N	\N	35	POSSE	Imóvel	Fotografar o imóvel
3d1f2e8d-0d2e-42a8-b180-fa9e3161064c	8d1846fd-f365-48c0-8da0-c22b567d7805	Serviços	Atualizar cadastro de água	\N	PENDENTE	Comprador	\N	\N	\N	36	POSSE	Serviços	Atualizar cadastro de água
187ad00f-cd32-4ece-b3aa-201c0de3e47f	8d1846fd-f365-48c0-8da0-c22b567d7805	Serviços	Atualizar cadastro de energia	\N	PENDENTE	Comprador	\N	\N	\N	37	POSSE	Serviços	Atualizar cadastro de energia
fc6d4daf-018a-4e74-9f2a-25829ed57555	8d1846fd-f365-48c0-8da0-c22b567d7805	Encargos	Verificar débitos de condomínio	\N	PENDENTE	Comprador	\N	\N	\N	38	POSSE	Encargos	Verificar débitos de condomínio
06e238f3-cf9e-4ffd-b794-11a6c7f7483f	8d1846fd-f365-48c0-8da0-c22b567d7805	Encargos	Verificar débitos de IPTU	\N	PENDENTE	Comprador	\N	\N	\N	39	POSSE	Encargos	Verificar débitos de IPTU
14971b77-e04e-4967-80d7-03efa9f61088	8d1846fd-f365-48c0-8da0-c22b567d7805	Imóvel ocupado	Não realizar retirada por conta própria	\N	PENDENTE	Comprador	\N	\N	\N	40	POSSE	Imóvel ocupado	Não realizar retirada por conta própria
fa980637-2478-4f01-84d2-95a71ea68c3e	8d1846fd-f365-48c0-8da0-c22b567d7805	Imóvel ocupado	Analisar estratégia de desocupação com advogado	\N	PENDENTE	Advogado	\N	\N	\N	41	POSSE	Imóvel ocupado	Analisar estratégia de desocupação com advogado
9e87812c-be4e-4a04-b515-892c2e37a492	8d1846fd-f365-48c0-8da0-c22b567d7805	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada	\N	PENDENTE	Advogado	\N	\N	\N	42	POSSE	Imóvel ocupado	Tentar solução amigável, se juridicamente adequada
5cfbf6cd-2954-4948-aeb6-4a5a3e98f601	8d1846fd-f365-48c0-8da0-c22b567d7805	Imóvel ocupado	Ajuizar medida judicial, se necessária	\N	PENDENTE	Advogado	\N	\N	\N	43	POSSE	Imóvel ocupado	Ajuizar medida judicial, se necessária
42829c10-8ef9-4617-bf60-a16df996be34	8d1846fd-f365-48c0-8da0-c22b567d7805	Planejamento	Elaborar orçamento e escopo da reforma	\N	PENDENTE	Engenheiro / Arquiteto	\N	\N	\N	44	REFORMA	Planejamento	Elaborar orçamento e escopo da reforma
7d062c76-893a-4f77-a4a8-58891732a3c9	8d1846fd-f365-48c0-8da0-c22b567d7805	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:32:29.522	\N	15	ANTES DO LANCE	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto
8de44d72-2520-4aab-9fe4-bccffe229fc6	8d1846fd-f365-48c0-8da0-c22b567d7805	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA	\N	CONCLUIDO	CAIXA / CCA	\N	2026-10-07 17:32:32.864	\N	16	ANTES DO LANCE	Financiamento/FGTS	Confirmar previamente eventual financiamento/FGTS com CAIXA
b75d878c-fdc7-4745-abfe-fe4a8d2f9646	8d1846fd-f365-48c0-8da0-c22b567d7805	Leilão	Registrar comprovante do lance vencedor	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:32:37.065	\N	17	ARREMATAÇÃO	Leilão	Registrar comprovante do lance vencedor
f5707f05-8f4a-42a5-8594-6fcb88f50985	8d1846fd-f365-48c0-8da0-c22b567d7805	Documentação	Guardar edital, termo e comunicações da arrematação	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:32:40.084	\N	18	ARREMATAÇÃO	Documentação	Guardar edital, termo e comunicações da arrematação
d64fdb83-1351-40b9-a43b-b43d49949300	8d1846fd-f365-48c0-8da0-c22b567d7805	Pagamento	Pagar comissão de 5% ao leiloeiro	\N	NAO_APLICAVEL	Comprador	\N	\N	\N	19	ARREMATAÇÃO	Pagamento	Pagar comissão de 5% ao leiloeiro
290ca82f-9c20-42ce-9d84-b6dec18c096b	8d1846fd-f365-48c0-8da0-c22b567d7805	CAIXA	Acompanhar homologação da arrematação	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:32:46.103	\N	20	ARREMATAÇÃO	CAIXA	Acompanhar homologação da arrematação
31d6c080-86a4-41fd-a3c0-a8e4f500bdfd	8d1846fd-f365-48c0-8da0-c22b567d7805	CAIXA	Selecionar agência de contratação	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:32:49.919	\N	22	PÓS-ARREMATAÇÃO	CAIXA	Selecionar agência de contratação
a2ff1803-7ec0-44e4-b67b-80d4a58dff38	8d1846fd-f365-48c0-8da0-c22b567d7805	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:32:51.96	\N	23	PÓS-ARREMATAÇÃO	CAIXA	Selecionar corretor/imobiliária credenciada CAIXA
e5ecac86-a752-47af-bd16-eca595adb3ee	8d1846fd-f365-48c0-8da0-c22b567d7805	Pagamento	Emitir boleto conforme orientação da CAIXA	\N	CONCLUIDO	Comprador / Corretor	\N	2026-10-07 17:32:54.302	\N	24	PÓS-ARREMATAÇÃO	Pagamento	Emitir boleto conforme orientação da CAIXA
ef10a266-c156-4679-8c8f-b03c3810e690	8d1846fd-f365-48c0-8da0-c22b567d7805	Pagamento	Pagar recursos próprios dentro do prazo do edital	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:32:56.405	\N	25	PÓS-ARREMATAÇÃO	Pagamento	Pagar recursos próprios dentro do prazo do edital
e24bf70c-c504-4694-8410-a16563b83ae5	8d1846fd-f365-48c0-8da0-c22b567d7805	Documentação	Receber documentação da CAIXA	\N	CONCLUIDO	Corretor / CAIXA	\N	2026-10-07 17:32:59.017	\N	26	PÓS-ARREMATAÇÃO	Documentação	Receber documentação da CAIXA
a4bfc41f-67c9-457b-bc38-e3034dcc6ba2	8d1846fd-f365-48c0-8da0-c22b567d7805	Escritura	Contratar tabelião e providenciar escritura, quando aplicável	\N	NAO_APLICAVEL	Tabelião	\N	\N	\N	27	PÓS-ARREMATAÇÃO	Escritura	Contratar tabelião e providenciar escritura, quando aplicável
ef7e38ad-fedd-46ca-9e72-30f1d5e80427	8d1846fd-f365-48c0-8da0-c22b567d7805	Prefeitura	Atualizar proprietário no cadastro municipal	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	31	PÓS-ARREMATAÇÃO	Prefeitura	Atualizar proprietário no cadastro municipal
3bfaedd5-95e5-428c-b4ed-881c73e4ea20	8d1846fd-f365-48c0-8da0-c22b567d7805	Registro	Obter matrícula atualizada com transferência para o comprador	\N	PENDENTE	Cartório	\N	\N	\N	30	PÓS-ARREMATAÇÃO	Registro	Obter matrícula atualizada com transferência para o comprador
906d91bd-5f01-48f5-a659-5b9180156b7d	8d1846fd-f365-48c0-8da0-c22b567d7805	Registro	Protocolar escritura/contrato no Registro de Imóveis	\N	PENDENTE	Comprador / Despachante	\N	\N	\N	29	PÓS-ARREMATAÇÃO	Registro	Protocolar escritura/contrato no Registro de Imóveis
04a04d07-0ec9-4eab-8724-083e013853d8	8d1846fd-f365-48c0-8da0-c22b567d7805	ITBI	Solicitar e pagar ITBI	\N	EM_ANDAMENTO	Comprador / Despachante	\N	\N	\N	28	PÓS-ARREMATAÇÃO	ITBI	Solicitar e pagar ITBI
9042eeae-01fd-4642-bcdc-2858d4b9b862	8d1846fd-f365-48c0-8da0-c22b567d7805	Execução	Contratar mão de obra	\N	PENDENTE	Comprador	\N	\N	\N	45	REFORMA	Execução	Contratar mão de obra
9e8b6a4a-a989-42f8-8a10-48cc63bdac70	8d1846fd-f365-48c0-8da0-c22b567d7805	Execução	Executar reforma	\N	PENDENTE	Prestadores	\N	\N	\N	46	REFORMA	Execução	Executar reforma
7bf503e2-f701-4351-877b-97193ef29a41	8d1846fd-f365-48c0-8da0-c22b567d7805	Finalização	Fazer limpeza e preparação para venda	\N	PENDENTE	Prestadores	\N	\N	\N	47	REFORMA	Finalização	Fazer limpeza e preparação para venda
9e36ae72-558b-4937-babc-6373daab1311	8d1846fd-f365-48c0-8da0-c22b567d7805	Mercado	Atualizar avaliação de mercado após reforma	\N	PENDENTE	Corretor	\N	\N	\N	48	VENDA	Mercado	Atualizar avaliação de mercado após reforma
b9ecfda5-9110-470d-940e-13a3cab46512	8d1846fd-f365-48c0-8da0-c22b567d7805	Financeiro	Definir preço de anúncio e preço mínimo	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	49	VENDA	Financeiro	Definir preço de anúncio e preço mínimo
ed379e8b-7382-4630-9a16-d61e594f5543	8d1846fd-f365-48c0-8da0-c22b567d7805	Tributário	Calcular eventual ganho de capital e impostos	\N	PENDENTE	Contador	\N	\N	\N	50	VENDA	Tributário	Calcular eventual ganho de capital e impostos
8668890d-c58f-40c3-8480-3ee9d89dc95c	8d1846fd-f365-48c0-8da0-c22b567d7805	Comercial	Publicar imóvel e conduzir visitas	\N	PENDENTE	Corretor	\N	\N	\N	51	VENDA	Comercial	Publicar imóvel e conduzir visitas
790a32b2-f197-4c27-9c7f-be11fa92aff2	8d1846fd-f365-48c0-8da0-c22b567d7805	Fechamento	Vender e receber recursos	\N	PENDENTE	Comprador / Corretor	\N	\N	\N	52	VENDA	Fechamento	Vender e receber recursos
1b679146-abc2-4807-9401-2c2fb714992d	8d1846fd-f365-48c0-8da0-c22b567d7805	Fechamento	Quitar eventual financiamento e calcular lucro líquido	\N	PENDENTE	Comprador / Contador	\N	\N	\N	53	VENDA	Fechamento	Quitar eventual financiamento e calcular lucro líquido
f2b75288-472a-40b1-ba86-a21c1b8293fc	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Conferência	Conferir número do imóvel CAIXA	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:29:14.418	\N	0	ANTES DO LANCE	Conferência	Conferir número do imóvel CAIXA
fa7702f9-e26f-47e3-9fb5-c039a891be5d	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Condomínio	Solicitar declaração de débitos condominiais	\N	CONCLUIDO	Comprador / Corretor	\N	2026-10-07 17:29:34.372	\N	5	ANTES DO LANCE	Condomínio	Solicitar declaração de débitos condominiais
29e47a89-f677-4240-ba04-f4788ae48e27	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Financeiro	Levantar preço de mercado e preço provável de revenda	\N	EM_ANDAMENTO	Corretor	\N	\N	\N	13	ANTES DO LANCE	Financeiro	Levantar preço de mercado e preço provável de revenda
b3a30017-d26f-45ba-97d5-6e25bce8d584	2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:30:15.145	\N	15	ANTES DO LANCE	Financeiro	Definir lance ideal, máximo aceitável e limite absoluto
bc89b6e4-7e77-46f7-be90-a3b7500d079f	8d1846fd-f365-48c0-8da0-c22b567d7805	Conferência	Conferir número do imóvel CAIXA	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:31:44.089	\N	0	ANTES DO LANCE	Conferência	Conferir número do imóvel CAIXA
a5a22e38-94b4-4260-8fe2-e59f23fa2069	8d1846fd-f365-48c0-8da0-c22b567d7805	Financeiro	Calcular investimento total projetado	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:32:26.304	\N	14	ANTES DO LANCE	Financeiro	Calcular investimento total projetado
9c85f087-4cff-4bdc-b797-f3bc8c881cbd	8d1846fd-f365-48c0-8da0-c22b567d7805	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento	\N	CONCLUIDO	Comprador	\N	2026-10-07 17:32:48.206	\N	21	ARREMATAÇÃO	CAIXA	Acessar portal CAIXA e selecionar forma de pagamento
\.


--
-- Data for Name: expenses; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.expenses (id, property_id, category, description, amount, date, receipt_path, notes, contractor, financial_category, renovation_id, status) FROM stdin;
3f13f1ce-10e2-425a-8217-1db9d10e2a78	3715ed79-b79b-43e1-abba-9c9d6702769f	CARTORIO	Taxa do cartório	12500.00	2026-10-06 00:00:00	\N		\N	REGULARIZATION	\N	PENDENTE
235f4006-afbf-48b0-9d1c-86a50c1346ab	3715ed79-b79b-43e1-abba-9c9d6702769f	CONDOMINIO	Débitos do Condominio	12500.00	2026-10-06 00:00:00	\N		\N	REGULARIZATION	\N	PENDENTE
29500197-3029-4cd4-b926-38456b300fea	3715ed79-b79b-43e1-abba-9c9d6702769f	IPTU	IPTU + Bombeiro	1000.00	2026-10-06 00:00:00	\N		\N	REGULARIZATION	\N	PENDENTE
378b463a-90e6-4e89-a8c9-5801cb890f26	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	IPTU	IPTU	800.00	2026-10-07 00:00:00	\N		\N	REGULARIZATION	\N	EFETIVADA
205a5be3-abfe-443b-81a9-35b776d8e621	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	ITBI	ITBI	1253.93	2026-10-07 00:00:00	\N		\N	REGULARIZATION	\N	EFETIVADA
d4bf7f37-cdad-4763-b035-b57b3d5cd278	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	CARTORIO	Escritura	2564.55	2026-10-07 00:00:00	\N		\N	REGULARIZATION	\N	EFETIVADA
7416364a-05b7-49ff-b4b7-d769cf43b1b8	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	CARTORIO	Atualização da certidão de inteiro teor	150.00	2026-10-08 00:00:00	\N		\N	REGULARIZATION	\N	EFETIVADA
3aaffab1-9aaf-4874-a05b-e8ad205c1ca5	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	OUTROS	Troca da fechadura	150.00	2026-10-26 00:00:00	\N		\N	RENOVATION	\N	EFETIVADA
073df20e-140e-4fcc-b86f-7b5395ba4545	3715ed79-b79b-43e1-abba-9c9d6702769f	OUTROS	Chaveiro	250.00	2026-10-26 00:00:00	\N	Chave + fechadura	\N	RENOVATION	\N	EFETIVADA
\.


--
-- Data for Name: partners; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.partners (id, type, name, document, email, phone, company, notes, created_at, updated_at) FROM stdin;
d77edc25-034f-4e90-b3d6-d87fa992bbf4	CORRETOR	André Luis Araújo			81 99671-5380	Tavares Vitorino		2026-09-23 19:38:04.616	2026-09-23 20:07:25.51
615d416c-312e-499c-8ba3-5192784e17e8	COMPRADOR	celio prado braganca jr	\N	celiobj@gmail.com	81991119535	\N	\N	2026-09-23 20:18:21.13	2026-09-23 20:18:21.13
979c016a-e5ff-4e99-9a02-ee6d52c6520c	LEILOEIRO	Venda direta Caixa	\N	\N	\N	\N	\N	2026-09-29 16:42:28.633	2026-09-29 16:42:28.633
\.


--
-- Data for Name: properties; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.properties (id, code, title, type, address, number, complement, neighborhood, city, state, zip_code, total_area, built_area, registry_number, description, status, notes, created_at, updated_at, negotiation_type, negotiation_deadline) FROM stdin;
ba98d9e3-b128-4d98-b19f-3a78afb8b4e1	CF-001	Apartamento modelo	APARTAMENTO	Rua das Flores	100	\N	Centro	Sao Paulo	SP	\N	\N	\N	\N	Imovel de exemplo para validar o primeiro acesso.	CANCELADO	\N	2026-09-20 22:02:15.178	2026-09-29 16:43:46.888	COMPRA_DIRETA	2026-09-29
fbe333c4-2f0b-43a9-9556-8d40e413cf3c	CF-0003	RES PRAIA DE JANGADA, bl 28, apt 304	APARTAMENTO	RUA DA PAZ	244	APTO. 302 BL 40	BARRA DE JANGADA	JABOATAO DOS GUARARAPES	PE	54460-312	68.38	41.56	68663	2 Quartos, �rea de Servi�o, Wc, Sala, Cozinha.	CANCELADO	Valor de avaliação: R$ 140.000,00\nValor mínimo de venda: R$ 81.964,82\nFORMAS DE PAGAMENTO ACEITAS:\n Recursos próprios.\n Permite utilização de FGTS. Consulte condições e enquadramento.\n\nREGRAS PARA PAGAMENTO DAS DESPESAS (caso existam):\n Condomínio: Sob responsabilidade do comprador, até o limite de 10% em relação ao valor de avaliação do imóvel. A CAIXA realizará o pagamento apenas do valor que exceder o limite de 10% do valor de avaliação.\n Tributos: Sob responsabilidade do comprador, quando o débito for inferior a 10% do valor de avaliação. A CAIXA paga integralmente quando o débito for superior a 10% do valor de avaliação.	2026-09-21 19:40:01.865	2026-09-28 21:11:53.092	\N	\N
be1b2aa8-c4e9-44ec-bbe6-388327ca395b	CF-0004	COND JATOBA RESERVA SAO LOURENÇO, BL 02 APT 103	APARTAMENTO	RUA CASA CAIADA	245 	APTO. 103 BL. 02 TIPO B	MURIBARA	SAO LOURENCO DA MATA	PE	54720-812	67.26	48.75	19939	2 Quartos, 1 Vaga na Garagem, Área de Serviço, Wc, Sala, Cozinha. .\n\n	CANCELADO	Valor de avaliação: R$ 140.000,00\nValor mínimo de venda: R$ 77.639,78\nFORMAS DE PAGAMENTO ACEITAS:\n Recursos próprios.\n Permite utilização de FGTS. Consulte condições e enquadramento.\n\nREGRAS PARA PAGAMENTO DAS DESPESAS (caso existam):\n Condomínio: Sob responsabilidade do comprador, até o limite de 10% em relação ao valor de avaliação do imóvel. A CAIXA realizará o pagamento apenas do valor que exceder o limite de 10% do valor de avaliação.\n Tributos: Sob responsabilidade do comprador, quando o débito for inferior a 10% do valor de avaliação. A CAIXA paga integralmente quando o débito for superior a 10% do valor de avaliação.	2026-09-24 18:55:16.889	2026-09-29 11:11:11.636	COMPRA_DIRETA	2026-09-28
7a3ef9b1-d4f9-449d-8301-4bf975b230f5	CF-0002	RES PRAIA DE JANGADA, bl40, apt 302	APARTAMENTO	RUA DA PAZ	244	APTO. 302 BL 40	BARRA DE JANGADA	JABOATAO DOS GUARARAPES	PE	54460-312	68.38	41.56	68663	2 Quartos, Área de Serviço, Wc, Sala, Cozinha.\n	CANCELADO	Valor de avaliação: R$ 151.000,00\nValor mínimo de venda: R$ 88.404,91\nFORMAS DE PAGAMENTO ACEITAS:\n Recursos próprios.\n Permite utilização de FGTS. Consulte condições e enquadramento.\n\nREGRAS PARA PAGAMENTO DAS DESPESAS (caso existam):\n Condomínio: Sob responsabilidade do comprador, até o limite de 10% em relação ao valor de avaliação do imóvel. A CAIXA realizará o pagamento apenas do valor que exceder o limite de 10% do valor de avaliação.\n Tributos: Sob responsabilidade do comprador, quando o débito for inferior a 10% do valor de avaliação. A CAIXA paga integralmente quando o débito for superior a 10% do valor de avaliação.	2026-09-21 19:16:58.777	2026-09-25 19:41:34.539	\N	\N
5e2378a6-41d2-4a0e-951b-7e6f97cf7050	CF-0005	RES ATLANTICA PALMEIRAS COND CLUBE BL21 APT 303	APARTAMENTO	AVENIDA DOUTOR PAULO PETRIBU	S/N	bl 21 APT 303	PIXETE 	SAO LOURENCO DA MATA	PE	54730-810	\N	45.35	23390	Quarto, 1 Vaga na Garagem, Área de Serviço, 2 Wc, Sala, Cozinha. .\n\n	REGULARIZACAO	Valor de avaliação: R$ 130.308,34\nValor mínimo de venda: R$ 63.002,80 ( desconto de 51,65%)\n\nFORMAS DE PAGAMENTO ACEITAS:\n Exclusivamente à vista (somente recursos próprios).\n\nREGRAS PARA PAGAMENTO DAS DESPESAS (caso existam):\n Condomínio: Sob responsabilidade do comprador, até o limite de 10% em relação ao valor de avaliação do imóvel. A CAIXA realizará o pagamento apenas do valor que exceder o limite de 10% do valor de avaliação.\n Tributos: Sob responsabilidade do comprador, quando o débito for inferior a 10% do valor de avaliação. A CAIXA paga integralmente quando o débito for superior a 10% do valor de avaliação	2026-09-28 21:18:48.591	2026-10-26 21:15:05.205	VENDA_ONLINE	2026-10-02
64d930e2-7025-4788-bbad-dfa2f3da00db	CF-0007	RESERVA CANDEIAS - APTO. 003 BL A	APARTAMENTO	R MAJOR MEDICO VICENTE FONSECA DE MATO	1129	APTO. 003 BL A	CANDEIAS	JABOATAO DOS GUARARAPES	PE	54440-370	66.11	45.82	77828	2 Quartos, 1 Vaga na Garagem, Área de Serviço, Wc, Sala, Cozinha.	CANCELADO	Código CAIXA: 878771406262-0\nValor de avaliação: R$ 260.000,00\nValor mínimo de venda: R$ 155.219,19 (desconto de 40,3%)\nQuartos: 2\nComarca: JABOATAO DOS GUARARAPES-PE\nOfício: 01\nInscrição imobiliária: 10317163\nAverbação dos leilões negativos: Em tratamento\nÁrea privativa CAIXA: 45,82 m²\nCondições e despesas CAIXA: Recursos próprios. Permite utilização de FGTS. Consulte condições e enquadramento. REGRAS PARA PAGAMENTO DAS DESPESAS (caso existam): Condomínio: Sob responsabilidade do comprador, até o limite de 10% em relação ao valor de avaliação do imóvel. A CAIXA realizará o pagamento apenas do valor que exceder o limite de 10% do valor de avaliação. Tributos: Sob responsabilidade do comprador, quando o débito for inferior a 10% do valor de avaliação. A CAIXA paga integralmente quando o débito for superior a 10% do valor de avaliação.	2026-09-30 17:02:18.659	2026-10-01 11:21:56.933	COMPRA_DIRETA	2026-09-30
a5b3f6cd-b474-4d01-aa07-df1e2407513a	CF-0006	RESIDENCIAL PRAIA DE JANGADA APTO. 302 BL 40	APARTAMENTO	RUA DA PAZ	244	APTO. 302 BL 40	BARRA DE JANGADA	JABOATAO DOS GUARARAPES	PE	54460-312	68.38	41.56	68663	2 Quartos, Área de Serviço, Wc, Sala, Cozinha.	CANCELADO	Código CAIXA: 855553502536-2\nValor de avaliação: R$ 151.000,00\nValor mínimo de venda: R$ 88.404,91 (desconto de 41,45%)\nQuartos: 2\nComarca: JABOATAO DOS GUARARAPES-PE\nOfício: 01\nInscrição imobiliária: 1309685103077406349\nAverbação dos leilões negativos: Averbado\nÁrea privativa CAIXA: 41,56 m²\nCondições e despesas CAIXA: Recursos próprios. Permite utilização de FGTS. Consulte condições e enquadramento. REGRAS PARA PAGAMENTO DAS DESPESAS (caso existam): Condomínio: Sob responsabilidade do comprador, até o limite de 10% em relação ao valor de avaliação do imóvel. A CAIXA realizará o pagamento apenas do valor que exceder o limite de 10% do valor de avaliação. Tributos: Sob responsabilidade do comprador, quando o débito for inferior a 10% do valor de avaliação. A CAIXA paga integralmente quando o débito for superior a 10% do valor de avaliação.	2026-09-30 16:59:08.929	2026-10-01 11:21:56.94	COMPRA_DIRETA	2026-09-30
3715ed79-b79b-43e1-abba-9c9d6702769f	CF-0008	RESERVA ATLANTICA FIGUEIRAS COND CLUBE - APTO. 204 BL 25	APARTAMENTO	AV. DOUTOR PAULO PETRIBU	550	APTO. 204 BL 25	TIUMA	SAO LOURENCO DA MATA	PE	54000-000	81.10	45.35	21039	2 Quartos, 1 Vaga na Garagem, Área de Serviço, 2 Wc, Sala, Cozinha.	REGULARIZACAO	Código CAIXA: 855553400314-4\nValor de avaliação: R$ 125.000,00\nValor mínimo de venda: R$ 62.697,37 (desconto de 49,84%)\nQuartos: 2\nComarca: SAO LOURENCO DA MATA-PE\nOfício: 01\nInscrição imobiliária: 22222015094396513\nAverbação dos leilões negativos: Averbado\nÁrea privativa CAIXA: 45,35 m²\nCondições e despesas CAIXA: Recursos próprios. Permite utilização de FGTS. Consulte condições e enquadramento. REGRAS PARA PAGAMENTO DAS DESPESAS (caso existam): Condomínio: Sob responsabilidade do comprador, até o limite de 10% em relação ao valor de avaliação do imóvel. A CAIXA realizará o pagamento apenas do valor que exceder o limite de 10% do valor de avaliação. Tributos: Sob responsabilidade do comprador, quando o débito for inferior a 10% do valor de avaliação. A CAIXA paga integralmente quando o débito for superior a 10% do valor de avaliação.	2026-10-02 12:42:19.348	2026-10-26 21:13:26.553	COMPRA_DIRETA	2026-10-05
\.


--
-- Data for Name: property_checklists; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.property_checklists (id, property_id, created_at, updated_at) FROM stdin;
96a8e37a-97b2-4a73-989a-c2a37b19eb1c	ba98d9e3-b128-4d98-b19f-3a78afb8b4e1	2026-09-20 22:49:43.035	2026-09-20 22:49:43.035
c1bd41e5-3cae-406e-9ef2-dbc479cdde77	7a3ef9b1-d4f9-449d-8301-4bf975b230f5	2026-09-21 19:16:58.802	2026-09-21 19:16:58.802
f5c9c269-6e1d-48d7-9f10-7bebcf8585c2	fbe333c4-2f0b-43a9-9556-8d40e413cf3c	2026-09-21 19:40:01.932	2026-09-21 19:40:01.932
cb575e4d-a640-4e65-8e1f-f9ba7c78100f	be1b2aa8-c4e9-44ec-bbe6-388327ca395b	2026-09-24 18:55:16.908	2026-09-24 18:55:16.908
2146977a-d5a5-4e6c-bea3-a1d4cb01f32b	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	2026-09-28 21:18:48.681	2026-09-28 21:18:48.681
f028e53a-a652-4e14-9eab-9abea5396f7e	a5b3f6cd-b474-4d01-aa07-df1e2407513a	2026-09-30 16:59:08.965	2026-09-30 16:59:08.965
1570fc1b-9651-4072-93d2-21e5cde1c8c0	64d930e2-7025-4788-bbad-dfa2f3da00db	2026-09-30 17:02:18.676	2026-09-30 17:02:18.676
8d1846fd-f365-48c0-8da0-c22b567d7805	3715ed79-b79b-43e1-abba-9c9d6702769f	2026-10-02 12:42:19.451	2026-10-02 12:42:19.451
\.


--
-- Data for Name: property_documents; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.property_documents (id, property_id, type, status, title, file_path, issued_at, expires_at, notes, created_at, updated_at, file_name, mime_type, file_size, document_date, uploaded_at) FROM stdin;
\.


--
-- Data for Name: property_events; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.property_events (id, property_id, type, title, description, occurred_at, metadata, created_at, user_id) FROM stdin;
6a6092ac-2424-4899-b069-64c838f963de	3715ed79-b79b-43e1-abba-9c9d6702769f	ARREMATACAO	Arrematação registrada	\N	2026-10-02 00:00:00	\N	2026-10-02 14:21:40.86	963ffdfe-181e-48f0-91df-5070f5432279
3e00e19f-1a47-4762-b98a-2be7f24e19fd	3715ed79-b79b-43e1-abba-9c9d6702769f	STATUS_CHANGE	Status do imóvel alterado	ARREMATADO → REGULARIZACAO	2026-10-02 17:05:21.919	\N	2026-10-02 17:05:21.919	963ffdfe-181e-48f0-91df-5070f5432279
1d725749-6b98-4a91-847c-bbb09f42a710	3715ed79-b79b-43e1-abba-9c9d6702769f	POSSESSION	Recebimento das chaves	\N	2026-10-26 21:13:00	\N	2026-10-26 21:13:26.543	963ffdfe-181e-48f0-91df-5070f5432279
6632e38c-2409-4ebf-8005-f392283c4cc2	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	POSSESSION	Recebimento das chaves	\N	2026-10-26 21:15:00	\N	2026-10-26 21:15:05.205	963ffdfe-181e-48f0-91df-5070f5432279
\.


--
-- Data for Name: property_possessions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.property_possessions (id, property_id, status, possession_date, occupant, notes, created_at, updated_at, occupation_status, key_received_date, inspection_date) FROM stdin;
106c8dc0-8ab6-438f-b21b-c1c52e7ae838	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	VACANT	\N	\N	\N	2026-10-01 17:23:17.07	2026-10-01 17:23:17.07	VACANT	\N	\N
cc8b05db-caf5-4ce6-acc8-6dfa47f42a0a	3715ed79-b79b-43e1-abba-9c9d6702769f	VACANT	2026-10-26 00:00:00	\N	\N	2026-10-26 21:12:13.734	2026-10-26 21:12:13.734	VACANT	2026-10-26 00:00:00	2026-10-26 00:00:00
\.


--
-- Data for Name: property_regularizations; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.property_regularizations (id, property_id, status, started_at, completed_at, notes, created_at, updated_at) FROM stdin;
1337269e-c7da-4e3a-8691-041a842bd317	3715ed79-b79b-43e1-abba-9c9d6702769f	NOT_STARTED	\N	\N	\N	2026-10-02 14:31:08.16	2026-10-02 14:31:26.609
16099743-66e6-492e-874a-7d44b34dc284	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	NOT_STARTED	\N	\N	\N	2026-10-01 14:41:07.069	2026-10-07 14:20:17.766
\.


--
-- Data for Name: property_status_history; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.property_status_history (id, property_id, from_status, to_status, changed_at) FROM stdin;
d1177096-adcf-4919-bab1-0a35308369a0	ba98d9e3-b128-4d98-b19f-3a78afb8b4e1	CANCELADO	EM_ANALISE	2026-09-29 12:56:12.874
d8ad1a06-0e4b-4aeb-b6a0-6625b96ec08b	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	EM_ANALISE	ARREMATADO	2026-09-29 16:43:34.534
35913a88-5872-4a2a-978b-d0868cf74ffb	ba98d9e3-b128-4d98-b19f-3a78afb8b4e1	EM_ANALISE	CANCELADO	2026-09-29 16:43:46.888
8052c040-6a6d-421d-a005-762331682f91	a5b3f6cd-b474-4d01-aa07-df1e2407513a	\N	EM_ANALISE	2026-09-30 16:59:08.948
183a3a5a-840b-4a6e-ab9c-b5a5c3f46da4	64d930e2-7025-4788-bbad-dfa2f3da00db	\N	EM_ANALISE	2026-09-30 17:02:18.665
8d900d72-cfdf-4da1-ac97-38e9df9049b2	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	ARREMATADO	REGULARIZACAO	2026-09-30 17:04:50.392
0177e16c-23ac-4901-8d27-71019e081ce4	64d930e2-7025-4788-bbad-dfa2f3da00db	EM_ANALISE	CANCELADO	2026-10-01 11:21:56.933
ee91c095-6752-45a8-8606-f7bcccb88451	a5b3f6cd-b474-4d01-aa07-df1e2407513a	EM_ANALISE	CANCELADO	2026-10-01 11:21:56.94
2f65846c-c333-41b7-993d-9868b294ccb7	3715ed79-b79b-43e1-abba-9c9d6702769f	\N	EM_ANALISE	2026-10-02 12:42:19.366
a017013a-f21e-4eaa-a94d-f980cd69a065	3715ed79-b79b-43e1-abba-9c9d6702769f	EM_ANALISE	ARREMATADO	2026-10-02 14:21:40.853
834415a9-5723-4414-9860-b1b0f8427a20	3715ed79-b79b-43e1-abba-9c9d6702769f	ARREMATADO	REGULARIZACAO	2026-10-02 17:05:21.909
\.


--
-- Data for Name: regularization_tasks; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.regularization_tasks (id, regularization_id, title, description, status, due_date, completed_at, responsible, notes, created_at, updated_at, category, cost, sort_order) FROM stdin;
027a97bb-dda6-470f-a38a-6240f6dc23cf	16099743-66e6-492e-874a-7d44b34dc284	Elaborar escritura quando aplicável	\N	PENDING	\N	\N	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:41:07.087	CARTORIO	\N	5
8a44d06a-66cb-4916-b53f-7ae38829ff98	16099743-66e6-492e-874a-7d44b34dc284	Assinar escritura ou contrato	\N	PENDING	\N	\N	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:41:07.087	CARTORIO	\N	6
2f06782c-43c4-4726-a5ca-277089668093	16099743-66e6-492e-874a-7d44b34dc284	Protocolar no Registro de Imóveis	\N	PENDING	\N	\N	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:41:07.087	CARTORIO	\N	7
bfe26510-adf4-4b17-819b-6b5d58ca7189	16099743-66e6-492e-874a-7d44b34dc284	Acompanhar protocolo	\N	PENDING	\N	\N	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:41:07.087	CARTORIO	\N	8
7c4c1875-1a69-4dd6-8145-6460702f327f	16099743-66e6-492e-874a-7d44b34dc284	Obter matrícula atualizada	\N	PENDING	\N	\N	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:41:07.087	CARTORIO	\N	9
4d6388bc-0d1f-43af-977c-7ce15ffd133f	16099743-66e6-492e-874a-7d44b34dc284	Conferir titularidade	\N	PENDING	\N	\N	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:41:07.087	JURIDICO	\N	10
357e8a32-9d62-4e5a-a1e0-be5c52d0f0f4	16099743-66e6-492e-874a-7d44b34dc284	Atualizar cadastro municipal	\N	PENDING	\N	\N	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:41:07.087	PREFEITURA	\N	11
52681c89-b89c-4cb9-9351-dcdfe3593885	16099743-66e6-492e-874a-7d44b34dc284	Atualizar cadastro do condomínio	\N	PENDING	\N	\N	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:41:07.087	CONDOMINIO	\N	12
4a4eca67-c540-42d7-b5b7-5e3cd84e1506	16099743-66e6-492e-874a-7d44b34dc284	Arquivar documentação final	\N	PENDING	\N	\N	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:41:07.087	DOCUMENTACAO	\N	13
42576e6d-2f44-4588-a04f-bf7e1ec16d26	16099743-66e6-492e-874a-7d44b34dc284	Receber documentação da CAIXA	\N	COMPLETED	\N	2026-10-01 14:47:46.96	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:47:46.961	CAIXA	\N	0
9ab5e975-0423-4eea-b939-b754340e5422	16099743-66e6-492e-874a-7d44b34dc284	Conferir termo de arrematação	\N	COMPLETED	\N	2026-10-01 14:47:48.784	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:47:48.785	DOCUMENTACAO	\N	1
d74bfab2-a553-49f1-a3c5-74a3b260869d	16099743-66e6-492e-874a-7d44b34dc284	Solicitar documentação necessária	\N	COMPLETED	\N	2026-10-01 14:47:54.14	\N	\N	2026-10-01 14:41:07.087	2026-10-01 14:47:54.145	DOCUMENTACAO	\N	2
bbd9af34-4670-4d45-8027-28b202d78509	1337269e-c7da-4e3a-8691-041a842bd317	Emitir ou calcular ITBI	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	ITBI	\N	3
7423bd4e-e4c4-4c38-abdc-07dd237cb5f6	1337269e-c7da-4e3a-8691-041a842bd317	Pagar ITBI	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	ITBI	\N	4
3acb4995-363d-40d7-857c-7e30bd922069	1337269e-c7da-4e3a-8691-041a842bd317	Elaborar escritura quando aplicável	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	CARTORIO	\N	5
fb0c9bff-a953-43c0-8f33-492562f13b8d	1337269e-c7da-4e3a-8691-041a842bd317	Assinar escritura ou contrato	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	CARTORIO	\N	6
fe0d0d3f-bab7-4c8e-b4eb-069d310f5d65	1337269e-c7da-4e3a-8691-041a842bd317	Protocolar no Registro de Imóveis	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	CARTORIO	\N	7
4f988c0c-2f9d-4bf4-9b7d-e582c4718733	1337269e-c7da-4e3a-8691-041a842bd317	Acompanhar protocolo	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	CARTORIO	\N	8
5109fdff-ce02-4102-b535-d09418b73f50	1337269e-c7da-4e3a-8691-041a842bd317	Obter matrícula atualizada	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	CARTORIO	\N	9
7032868a-03f9-4adc-9896-864f93cdf211	1337269e-c7da-4e3a-8691-041a842bd317	Conferir titularidade	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	JURIDICO	\N	10
bcef12f2-a61a-4324-b6cd-9bdc01ac3c66	1337269e-c7da-4e3a-8691-041a842bd317	Atualizar cadastro municipal	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	PREFEITURA	\N	11
694170fd-ebf0-41a1-9fda-9db669a4565e	1337269e-c7da-4e3a-8691-041a842bd317	Atualizar cadastro do condomínio	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	CONDOMINIO	\N	12
9286cb86-44b5-45bf-97b6-a696731ff4d2	1337269e-c7da-4e3a-8691-041a842bd317	Arquivar documentação final	\N	PENDING	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:08.172	DOCUMENTACAO	\N	13
11d61778-a6c6-4e3c-b74a-0a19ea4eaf51	1337269e-c7da-4e3a-8691-041a842bd317	Receber documentação da CAIXA	\N	COMPLETED	\N	2026-10-02 14:31:14.455	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:14.456	CAIXA	\N	0
206cec3c-7100-4214-b5ac-2766e6d29b9c	1337269e-c7da-4e3a-8691-041a842bd317	Conferir termo de arrematação	\N	COMPLETED	\N	2026-10-02 14:31:17.934	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:17.936	DOCUMENTACAO	\N	1
5bee0609-89ee-448d-87b0-5c87414a919e	1337269e-c7da-4e3a-8691-041a842bd317	Solicitar documentação necessária	\N	IN_PROGRESS	\N	\N	\N	\N	2026-10-02 14:31:08.172	2026-10-02 14:31:22.547	DOCUMENTACAO	\N	2
16955795-212c-4eca-ad91-6b9f45eb959d	16099743-66e6-492e-874a-7d44b34dc284	Emitir ou calcular ITBI	\N	COMPLETED	\N	2026-10-07 14:19:59.006	\N	\N	2026-10-01 14:41:07.087	2026-10-07 14:19:59.008	ITBI	\N	3
ddd93004-30cb-4586-932d-d3dafce22a09	16099743-66e6-492e-874a-7d44b34dc284	Pagar ITBI	\N	COMPLETED	\N	2026-10-07 14:20:03.916	\N	\N	2026-10-01 14:41:07.087	2026-10-07 14:20:03.921	ITBI	\N	4
\.


--
-- Data for Name: renovations; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.renovations (id, property_id, description, supplier, planned_amount, actual_amount, start_date, end_date, status, contracted_amount) FROM stdin;
\.


--
-- Data for Name: sale_scenarios; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.sale_scenarios (id, property_id, name, status, projected_sale_price, projected_brokerage, projected_taxes, expected_sale_date, notes, created_at, updated_at, brokerage_percent, other_sale_costs, net_profit, roi) FROM stdin;
1d6b9022-3c10-4973-a24b-17d3bfb77c10	3715ed79-b79b-43e1-abba-9c9d6702769f	Conservador	DRAFT	112500.00	5625.00	0.00	\N	\N	2026-10-02 14:23:24.766	2026-10-02 14:23:24.766	5.0000	0.00	44177.00	70.4600
62dff452-27f8-4929-b485-bba27679c2cb	5e2378a6-41d2-4a0e-951b-7e6f97cf7050	Conservador	DRAFT	117277.51	5863.88	0.00	\N	\N	2026-10-02 14:25:04.031	2026-10-02 14:25:04.031	5.0000	0.00	48410.60	76.8385
\.


--
-- Data for Name: sales; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.sales (id, property_id, buyer, sale_amount, sale_date, brokerage, taxes, notes) FROM stdin;
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.users (id, name, email, password_hash, role, active, created_at, updated_at) FROM stdin;
963ffdfe-181e-48f0-91df-5070f5432279	Administrador	admin@admin.com	$2b$10$kQu4AjJUKBE/SwmnolbokeMeKIiS86IXzB1xDk6S77NSETfoqjitC	ADMIN	t	2026-09-20 22:02:15.168	2026-09-20 22:02:15.168
8e94be1e-09bb-43d1-bf1e-e9d30b8a562d	celio prado braganca jr	celiobj@gmail.com	$2b$10$GX9NtgwWexWE5y3c3C.7ZeEYIJkXDtPJu40hm./de4t47kOiazjwe	INVESTIDOR	t	2026-09-25 19:40:02.638	2026-10-06 17:08:46.234
\.


--
-- Name: _prisma_migrations _prisma_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public._prisma_migrations
    ADD CONSTRAINT _prisma_migrations_pkey PRIMARY KEY (id);


--
-- Name: acquisitions acquisitions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.acquisitions
    ADD CONSTRAINT acquisitions_pkey PRIMARY KEY (id);


--
-- Name: auctions auctions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.auctions
    ADD CONSTRAINT auctions_pkey PRIMARY KEY (id);


--
-- Name: checklist_items checklist_items_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.checklist_items
    ADD CONSTRAINT checklist_items_pkey PRIMARY KEY (id);


--
-- Name: expenses expenses_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.expenses
    ADD CONSTRAINT expenses_pkey PRIMARY KEY (id);


--
-- Name: partners partners_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.partners
    ADD CONSTRAINT partners_pkey PRIMARY KEY (id);


--
-- Name: properties properties_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.properties
    ADD CONSTRAINT properties_pkey PRIMARY KEY (id);


--
-- Name: property_checklists property_checklists_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_checklists
    ADD CONSTRAINT property_checklists_pkey PRIMARY KEY (id);


--
-- Name: property_documents property_documents_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_documents
    ADD CONSTRAINT property_documents_pkey PRIMARY KEY (id);


--
-- Name: property_events property_events_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_events
    ADD CONSTRAINT property_events_pkey PRIMARY KEY (id);


--
-- Name: property_possessions property_possessions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_possessions
    ADD CONSTRAINT property_possessions_pkey PRIMARY KEY (id);


--
-- Name: property_regularizations property_regularizations_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_regularizations
    ADD CONSTRAINT property_regularizations_pkey PRIMARY KEY (id);


--
-- Name: property_status_history property_status_history_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_status_history
    ADD CONSTRAINT property_status_history_pkey PRIMARY KEY (id);


--
-- Name: regularization_tasks regularization_tasks_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.regularization_tasks
    ADD CONSTRAINT regularization_tasks_pkey PRIMARY KEY (id);


--
-- Name: renovations renovations_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.renovations
    ADD CONSTRAINT renovations_pkey PRIMARY KEY (id);


--
-- Name: sale_scenarios sale_scenarios_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sale_scenarios
    ADD CONSTRAINT sale_scenarios_pkey PRIMARY KEY (id);


--
-- Name: sales sales_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sales
    ADD CONSTRAINT sales_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: acquisitions_property_id_key; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX acquisitions_property_id_key ON public.acquisitions USING btree (property_id);


--
-- Name: acquisitions_status_purchase_date_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX acquisitions_status_purchase_date_idx ON public.acquisitions USING btree (status, purchase_date);


--
-- Name: auctions_property_id_key; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX auctions_property_id_key ON public.auctions USING btree (property_id);


--
-- Name: checklist_items_checklist_id_category_status_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX checklist_items_checklist_id_category_status_idx ON public.checklist_items USING btree (checklist_id, category, status);


--
-- Name: expenses_property_id_category_date_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX expenses_property_id_category_date_idx ON public.expenses USING btree (property_id, category, date);


--
-- Name: expenses_renovation_id_date_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX expenses_renovation_id_date_idx ON public.expenses USING btree (renovation_id, date);


--
-- Name: partners_document_key; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX partners_document_key ON public.partners USING btree (document);


--
-- Name: partners_type_name_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX partners_type_name_idx ON public.partners USING btree (type, name);


--
-- Name: properties_city_neighborhood_status_type_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX properties_city_neighborhood_status_type_idx ON public.properties USING btree (city, neighborhood, status, type);


--
-- Name: properties_code_key; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX properties_code_key ON public.properties USING btree (code);


--
-- Name: property_checklists_property_id_key; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX property_checklists_property_id_key ON public.property_checklists USING btree (property_id);


--
-- Name: property_documents_expires_at_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX property_documents_expires_at_idx ON public.property_documents USING btree (expires_at);


--
-- Name: property_documents_property_id_type_status_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX property_documents_property_id_type_status_idx ON public.property_documents USING btree (property_id, type, status);


--
-- Name: property_events_property_id_occurred_at_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX property_events_property_id_occurred_at_idx ON public.property_events USING btree (property_id, occurred_at);


--
-- Name: property_events_property_id_type_occurred_at_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX property_events_property_id_type_occurred_at_idx ON public.property_events USING btree (property_id, type, occurred_at);


--
-- Name: property_events_user_id_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX property_events_user_id_idx ON public.property_events USING btree (user_id);


--
-- Name: property_possessions_property_id_key; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX property_possessions_property_id_key ON public.property_possessions USING btree (property_id);


--
-- Name: property_possessions_status_possession_date_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX property_possessions_status_possession_date_idx ON public.property_possessions USING btree (status, possession_date);


--
-- Name: property_regularizations_property_id_key; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX property_regularizations_property_id_key ON public.property_regularizations USING btree (property_id);


--
-- Name: property_regularizations_status_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX property_regularizations_status_idx ON public.property_regularizations USING btree (status);


--
-- Name: property_status_history_property_id_changed_at_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX property_status_history_property_id_changed_at_idx ON public.property_status_history USING btree (property_id, changed_at);


--
-- Name: regularization_tasks_regularization_id_status_due_date_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX regularization_tasks_regularization_id_status_due_date_idx ON public.regularization_tasks USING btree (regularization_id, status, due_date);


--
-- Name: sale_scenarios_property_id_expected_sale_date_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX sale_scenarios_property_id_expected_sale_date_idx ON public.sale_scenarios USING btree (property_id, expected_sale_date);


--
-- Name: sale_scenarios_property_id_status_idx; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX sale_scenarios_property_id_status_idx ON public.sale_scenarios USING btree (property_id, status);


--
-- Name: sales_property_id_key; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX sales_property_id_key ON public.sales USING btree (property_id);


--
-- Name: users_email_key; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX users_email_key ON public.users USING btree (email);


--
-- Name: acquisitions acquisitions_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER acquisitions_activity AFTER INSERT OR DELETE OR UPDATE ON public.acquisitions FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: auctions auctions_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER auctions_activity AFTER INSERT OR DELETE OR UPDATE ON public.auctions FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: checklist_items checklist_items_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER checklist_items_activity AFTER INSERT OR DELETE OR UPDATE ON public.checklist_items FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: expenses expenses_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER expenses_activity AFTER INSERT OR DELETE OR UPDATE ON public.expenses FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: property_checklists property_checklists_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER property_checklists_activity AFTER INSERT OR DELETE OR UPDATE ON public.property_checklists FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: property_documents property_documents_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER property_documents_activity AFTER INSERT OR DELETE OR UPDATE ON public.property_documents FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: property_events property_events_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER property_events_activity AFTER INSERT OR DELETE OR UPDATE ON public.property_events FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: property_possessions property_possessions_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER property_possessions_activity AFTER INSERT OR DELETE OR UPDATE ON public.property_possessions FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: property_regularizations property_regularizations_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER property_regularizations_activity AFTER INSERT OR DELETE OR UPDATE ON public.property_regularizations FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: property_status_history property_status_history_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER property_status_history_activity AFTER INSERT OR DELETE OR UPDATE ON public.property_status_history FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: regularization_tasks regularization_tasks_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER regularization_tasks_activity AFTER INSERT OR DELETE OR UPDATE ON public.regularization_tasks FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: renovations renovations_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER renovations_activity AFTER INSERT OR DELETE OR UPDATE ON public.renovations FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: sale_scenarios sale_scenarios_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER sale_scenarios_activity AFTER INSERT OR DELETE OR UPDATE ON public.sale_scenarios FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: sales sales_activity; Type: TRIGGER; Schema: public; Owner: postgres
--

CREATE TRIGGER sales_activity AFTER INSERT OR DELETE OR UPDATE ON public.sales FOR EACH ROW EXECUTE FUNCTION public.touch_property_activity();


--
-- Name: acquisitions acquisitions_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.acquisitions
    ADD CONSTRAINT acquisitions_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: auctions auctions_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.auctions
    ADD CONSTRAINT auctions_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: checklist_items checklist_items_checklist_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.checklist_items
    ADD CONSTRAINT checklist_items_checklist_id_fkey FOREIGN KEY (checklist_id) REFERENCES public.property_checklists(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: expenses expenses_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.expenses
    ADD CONSTRAINT expenses_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: expenses expenses_renovation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.expenses
    ADD CONSTRAINT expenses_renovation_id_fkey FOREIGN KEY (renovation_id) REFERENCES public.renovations(id) ON UPDATE CASCADE ON DELETE SET NULL;


--
-- Name: property_checklists property_checklists_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_checklists
    ADD CONSTRAINT property_checklists_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: property_documents property_documents_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_documents
    ADD CONSTRAINT property_documents_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: property_events property_events_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_events
    ADD CONSTRAINT property_events_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: property_events property_events_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_events
    ADD CONSTRAINT property_events_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE CASCADE ON DELETE SET NULL;


--
-- Name: property_possessions property_possessions_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_possessions
    ADD CONSTRAINT property_possessions_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: property_regularizations property_regularizations_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_regularizations
    ADD CONSTRAINT property_regularizations_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: property_status_history property_status_history_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.property_status_history
    ADD CONSTRAINT property_status_history_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: regularization_tasks regularization_tasks_regularization_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.regularization_tasks
    ADD CONSTRAINT regularization_tasks_regularization_id_fkey FOREIGN KEY (regularization_id) REFERENCES public.property_regularizations(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: renovations renovations_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.renovations
    ADD CONSTRAINT renovations_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: sale_scenarios sale_scenarios_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sale_scenarios
    ADD CONSTRAINT sale_scenarios_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- Name: sales sales_property_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.sales
    ADD CONSTRAINT sales_property_id_fkey FOREIGN KEY (property_id) REFERENCES public.properties(id) ON UPDATE CASCADE ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict Fuba8bTwkVgcFcDoZgVLptMp6ANISE1WOg9T75f8aSdmZP0L3nGIpZQs8ygsqSo

