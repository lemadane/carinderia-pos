# Carinderia POS SaaS MVP

A complete, runnable, production-structured Point of Sale (POS) Multi-Tenant Software-as-a-Service (SaaS) application built in Go.

It is tailored for Philippine carinderias and similar small food businesses, offering database-per-tenant isolation, cashier POS screens, sales logging, settings configuration, progressive web app (PWA) capabilities, and hot database backups.

---

## 🛠️ Technology Stack

* **Language**: Go (`go1.22.5+`)
* **Routing**: [MasterRouter](file:///home/lem/Projects/go/masterrouter) (MVC support, HTMX integration, custom error mapping, request ID middleware, structured logging)
* **Database**: [MasterKeeper](file:///home/lem/Projects/go/masterkeeper) (Lightweight transactional key-value/document store with write serialization, MVCC, WAL, compaction, and hot backups)
* **Rendering**: [PTEGo](file:///home/lem/Projects/go/ptego) (Piped Template Engine in Go supporting layout nesting, component slots, and partial HTML fragment rendering)
* **Frontend**:
  * **Bulma CSS** (Sleek dark-green theme colors, mobile-first design)
  * **HTMX** (Interactive single-page page transitions and fragment swaps)
  * **Alpine.js** (Temporary client-side state binding for cashier POS cart calculations)
* **PWA**: Installable web app shell featuring service worker caches and offline fallbacks.

---

## 📂 Project Directory Structure

```
carinderia.pos/
├── cmd/
│   ├── backup/              # Administrative command-line hot backup tool
│   │   └── main.go
│   └── server/              # Web application server entrypoint
│       └── main.go
├── internal/
│   ├── app/                 # Main application orchestrator & routing
│   │   ├── app.go
│   │   └── app_test.go      # HTTP router & PWA integration tests
│   ├── config/              # Configuration loaders and environment variables
│   │   └── config.go
│   ├── dashboard/           # Dashboard handlers and metrics services
│   │   └── handler.go
│   ├── httperror/           # Sentinel API errors & validation structures
│   │   └── errors.go
│   ├── idgen/               # UUID v4 generator utility
│   │   ├── uuid.go
│   │   └── uuid_test.go
│   ├── money/               # Centavos arithmetic and format parse utilities
│   │   ├── money.go
│   │   └── money_test.go
│   ├── platform/            # Central platform tenant registry repository
│   │   ├── model/
│   │   │   └── tenant.go
│   │   └── repository/
│   │       └── tenant_repo.go
│   ├── product/             # Menu catalog services, repository & handlers
│   │   ├── handler.go
│   │   ├── product_test.go  # Product CRUD & validation tests
│   │   ├── repository.go
│   │   └── service.go
│   ├── render/              # PTEGo Template adapter mapping router.Renderer
│   │   └── ptego_adapter.go
│   ├── sale/                # Sales transactions services, repository & handlers
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── sale_test.go     # Checkout centavos recalculation tests
│   │   └── service.go
│   ├── tenant/              # Multi-tenant directory logic & provisioning
│   │   ├── handler.go
│   │   ├── manager.go       # Lazy-loaded database handle pool
│   │   ├── middleware.go    # Route parameter resolution middleware
│   │   ├── provision.go     # Transactional directory provisioner & seeds
│   │   └── provision_test.go # Slug validation & data isolation tests
│   └── tenantcontext/       # Shared tenant contexts preventing import loops
│       └── context.go
└── web/                     # Web templates & static PWA assets
    ├── embed.go             # Go embed.FS declarations
    ├── static/              # CSS, vendor assets, PWA icons, sw.js & manifest
    └── templates/           # PTEGo layout and page templates
```

---

## 🚦 Step-by-Step Setup & Usage Procedure

Follow this step-by-step walkthrough to get the application running on your local machine, register new food establishments, process orders, and manage data.

### Step 1: Verify Go Installation
Ensure you have Go installed on your machine.
```bash
go version
```
*Note: This project is built using Go features matching Go 1.22+.*

### Step 2: Download Dependencies
Sync and build module linkages. This resolves sibling reference paths for libraries:
```bash
go mod tidy
```

### Step 3: Run the Application Server
Launch the POS server using standard Go commands:
```bash
go run ./cmd/server
```
Upon startup, the console prints structured logs:
```
time=2026-07-27T16:20:00 level=INFO msg="Starting Carinderia POS SaaS MVP" env=development addr=:8080 data_dir=./data log_level=debug
time=2026-07-27T16:20:01 level=INFO msg="seeding development demo tenant" slug=lemuels-carinderia
time=2026-07-27T16:20:02 level=INFO msg="tenant provisioned successfully" tenant=lemuels-carinderia uuid=7e032e62-4ed0-4543-a0ff-ff0df23ef576
```
*Note: In development environment mode, a sample tenant `lemuels-carinderia` is seeded automatically with demo items (Pork Adobo, Sinigang, Pancit, Rice, Soda).*

---

## 🏬 How to Add & Use a Tenant (Carinderia)

### Step 4: Register a New Tenant (Food Business)
1. Open your browser and navigate to the platform directory landing page: **`http://localhost:8080/`**
2. Click **"Register your Carinderia"** or navigate directly to **`http://localhost:8080/tenants/register`**
3. Fill out the registration form:
   * **Carinderia Name**: `Nanay's Lutong Bahay`
   * **Business Address Slug**: `nanays-kainan` (This becomes the URL prefix `nanays-kainan` used in `/app/nanays-kainan/...`)
   * **Physical Address**: `456 Taft Avenue, Manila`
   * **Contact Number**: `0917-123-4567`
4. Click **"Submit Registration"**.
5. The application triggers the transactional provisioning pipeline. If successful, you are redirected to your store's dashboard: **`http://localhost:8080/app/nanays-kainan/dashboard`**

### Step 5: Configure Shop Settings & Receipts
1. Inside the tenant app view, navigate to **Settings** in the navbar: **`http://localhost:8080/app/nanays-kainan/settings`**
2. Modify fields:
   * Edit/Update address or contact number.
   * Add a custom **Receipt Greeting Message** (e.g. *"Salamat po! Balik kayo muli!"*).
3. Click **"Save Configuration"**. The profile is committed to the tenant database and synchronized in the central platform index.

### Step 6: Add Menu Products
1. Click **Products** in the navbar: **`http://localhost:8080/app/nanays-kainan/products`**
2. Click **"Add New Product"** on the right side.
3. Fill out the item details:
   * **Product Code**: `SKG01`
   * **Product Name**: `Sinigang na Baboy`
   * **Category**: `Ulam`
   * **Unit Price (₱)**: `120.00`
   * **Description**: `Sour soup with fresh pork ribs and vegetables.`
   * **Availability Checkbox**: Checked (Visible in cashier grid)
4. Click **"Create Product"**. It is now registered in your catalog. You can edit detail fields or toggle active sale availability directly from the products table.

### Step 7: Process a Sale (Cashier POS)
1. Click **POS Cashier** in the navbar: **`http://localhost:8080/app/nanays-kainan/pos`**
2. Use the search input or category filter tabs (e.g. *Ulam*, *Extra*, *Drinks*) to find items.
3. Click items (e.g. click `Sinigang na Baboy` and `Rice`) to add them to your cart.
4. Adjust quantities in the cart panel (Right-hand column) using the `+` or `-` buttons.
5. Choose payment method: **Cash**.
6. Set optional **Discount (₱)** (e.g. enter `10.00` for a senior citizen discount).
7. Enter **Cash Received (₱)** (e.g. enter `500.00` if customer handed a 500-peso bill).
8. The change is calculated automatically on the client side.
9. Click **"Complete Transaction"**. The order details are committed.

### Step 8: View Receipt & Void Transactions
1. Upon completing the sale, you are redirected to the printable sales receipt page: **`http://localhost:8080/app/nanays-kainan/sales/{saleID}`**
2. Check the receipt details: business details, sequential receipt number, item subtotal, discount, cash, and change.
3. Click **"Print Receipt"** to print or save as PDF using browser printing.
4. To view all past orders, click **Sales History** in the navbar: **`http://localhost:8080/app/nanays-kainan/sales`**
5. If an order was entered by mistake, open its details and click **"Void Transaction"**. The order status switches to `Voided` and the transaction total is subtracted from your dashboard revenue stats.

---

## 🧪 Running Automated Tests

To verify strict multitenant database isolation, currency math, and PWA routers, execute:
```bash
go test -v ./...
```

---

## 🗄️ Run Database Backups

To perform hot, transaction-safe database backups of all registered shops and main directories:
```bash
go run ./cmd/backup --destination ./backups
```
This output folder contains:
* `manifest.json`: Map details of active database locations.
* `main/`: Backup folder of the central registry database.
* `tenants/{tenantUUID}/`: Backed-up directories containing isolated transactional logs for each tenant.
