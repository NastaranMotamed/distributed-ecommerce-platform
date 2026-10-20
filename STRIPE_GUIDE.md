> Historical design walkthrough: examples below describe an earlier implementation. Use [README.md](README.md) and [CONFIGURATION.md](CONFIGURATION.md) for the verified API. Current payments accept only an order ID, obtain pricing from the stored Catalog-backed order, and require the authenticated owner. Do not run legacy client-amount or event-triggered payment examples.

# Stripe Integration - آموزش جامع

## فهرست مطالب
1. [مقدمه‌ای بر Stripe](#مقدمه)
2. [مفاهیم کلیدی](#مفاهیم)
3. [تنظیم حساب Stripe](#تنظیم)
4. [توضیح کد Stripe Client](#stripe-client)
5. [توضیح Payment Service](#payment-service)
6. [توضیح Payment Handler](#payment-handler)
7. [جریان کار پرداخت](#جریان)
8. [مثال‌های عملی](#مثال‌ها)

---

## مقدمه {#مقدمه}

### Stripe چیست؟

Stripe یک پلتفرم پردازش پرداخت آنلاین است که به شما اجازه می‌دهد:
- پرداخت‌های کارت اعتباری را بپذیرید
- محفظه‌سازی داده‌های حساس کارت
- مدیریت ریفند و بازپرداخت
- دریافت تأیید‌های ایمن از سرور

### چرا Stripe؟

✅ **امنیت:** PCI DSS Level 1 مطابقت
✅ **قابل اعتماد:** بیش از 100 کشور پشتیبانی می‌شود
✅ **انعطاف‌پذیری:** بسیاری از گزینه‌های پرداخت
✅ **آسان:** وب‌هوک‌های قوی و API ساده

---

## مفاهیم کلیدی {#مفاهیم}

### 1. Payment Intent

**تعریف:** درخواست پرداخت که شامل تمام اطلاعات پرداخت است

**حالت‌ها:**
```
requires_payment_method  → مشتری باید روش پرداخت انتخاب کند
requires_action          → نیاز به تأیید اضافی (3D Secure)
requires_confirmation    → آماده برای تأیید
succeeded                → پرداخت موفق
processing               → درحال پردازش
canceled                 → لغو شده
```

### 2. Client Secret

**تعریف:** رمز محرمانه‌ای که به کلاینت فرست‌اند برای تأیید کردن پرداخت

**کاربرد:**
- فرونت‌اند از آن برای نمایش فرم پرداخت استفاده می‌کند
- تأیید اینکه فرونت می‌تواند این Payment Intent را کامل کند

```
payment_intent_secret_xyz123
┌─────────────────────────────────┐
│  شامل ID و رمز محرمانه          │
│  فقط در فرونت‌اند استفاده می‌شود │
└─────────────────────────────────┘
```

### 3. Webhook

**تعریف:** اطلاع‌رسانی‌های واقعی‌وقت از Stripe به سرور شما

**رویدادهای مهم:**
- `payment_intent.succeeded` - پرداخت موفق
- `payment_intent.payment_failed` - پرداخت ناموفق
- `charge.refunded` - بازپرداخت

### 4. Metadata

**تعریف:** داده‌های اضافی که می‌توانید به Payment Intent اضافه کنید

```json
{
  "order_id": "12345",
  "user_id": "67890",
  "product": "laptop"
}
```

### 5. Currency

**تعریف:** واحد پول برای پرداخت

```
usd  → دلار آمریکا
eur  → یورو
gbp  → پوند انگلیس
irr  → ریال ایران (در برخی منطقه‌ها)
```

---

## تنظیم حساب Stripe {#تنظیم}

### گام 1: ایجاد حساب

```
1. برروید: https://dashboard.stripe.com
2. ثبت‌نام یا ورود کنید
3. اطلاعات شرکت را پر کنید
```

### گام 2: دریافت API Keys

```
Stripe Dashboard
  → Developers
    → API Keys
      → Secret Key (sk_test_...)
      → Publishable Key (pk_test_...)
```

### گام 3: تنظیم Webhook

```
Stripe Dashboard
  → Developers
    → Webhooks
      → Add endpoint
        → URL: https://yourdomain.com/payments/webhook
        → Events: payment_intent.succeeded, payment_intent.payment_failed
      → سپس Signing secret را دریافت کنید (whsec_...)
```

### گام 4: متغیرهای محیطی

```.env
STRIPE_SECRET_KEY=sk_test_your_secret_key_here
STRIPE_WEBHOOK_SECRET=whsec_your_webhook_secret_here
STRIPE_CURRENCY=usd
```

---

## توضیح کد Stripe Client {#stripe-client}

### فایل: `payment-service/internal/stripe/client.go`

```go
package stripe

import (
    "context"
    "fmt"
    "github.com/stripe/stripe-go/v78"
    "github.com/stripe/stripe-go/v78/paymentintent"
)

// Client واسط برای تعامل با Stripe
type Client interface {
    CreatePaymentIntent(ctx context.Context, amount string, currency string, 
        orderID int64, userID int64, paymentMethodID string) (*stripe.PaymentIntent, error)
    VerifyWebhookSignature(payload []byte, signatureHeader string) (stripe.Event, error)
}

// پیاده‌سازی واقعی
type stripeClientImpl struct {
    secretKey     string          // کلید سری Stripe
    webhookSecret string          // رمز سری وب‌هوک
}
```

### متد 1: NewClient

```go
func NewClient(secretKey string, webhookSecret string) Client {
    stripe.Key = secretKey  // تنظیم کلید کتابخانه stripe-go
    return &stripeClientImpl{
        secretKey:     secretKey,
        webhookSecret: webhookSecret,
    }
}
```

**توضیح:**
- کلیدهای Stripe را تنظیم می‌کند
- یک نمونه جدید از Stripe Client برمی‌گرداند

**نمونه استفاده:**
```go
client := stripe.NewClient(
    "sk_test_abc123...",
    "whsec_xyz789...",
)
```

### متد 2: CreatePaymentIntent

```go
func (s *stripeClientImpl) CreatePaymentIntent(ctx context.Context, 
    amount string, currency string, orderID int64, userID int64, 
    paymentMethodID string) (*stripe.PaymentIntent, error) {
    
    // 1️⃣ تنظیم currency
    if currency == "" {
        currency = "usd"
    }

    // 2️⃣ تبدیل مبلغ به سنت (Stripe از واحد کوچک استفاده می‌کند)
    amountCents, err := convertAmountToCents(amount)
    if err != nil {
        return nil, err
    }

    // 3️⃣ ایجاد پارامترها
    params := &stripe.PaymentIntentParams{
        Amount:   stripe.Int64(amountCents),           // 9999 (برای $99.99)
        Currency: stripe.String(strings.ToLower(currency)),
        
        // داده‌های اضافی برای ردیابی
        Metadata: map[string]string{
            "order_id": strconv.FormatInt(orderID, 10),
            "user_id":  strconv.FormatInt(userID, 10),
        },
        
        // فقط پرداخت کارتی را بپذیر
        PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
    }

    // 4️⃣ اگر روش پرداخت از قبل ثبت شده باشد
    if paymentMethodID != "" {
        params.PaymentMethod = stripe.String(paymentMethodID)
        params.Confirm = stripe.Bool(true)  // تأیید خودکار
    }

    // 5️⃣ درخواست از Stripe
    intent, err := paymentintent.New(params)
    if err != nil {
        return nil, fmt.Errorf("stripe payment intent creation failed: %w", err)
    }

    return intent, nil
}
```

**جریان کار:**

```
مبلغ: "99.99" USD
         ↓
تبدیل به سنت: 9999
         ↓
ایجاد پارامترها
         ↓
درخواست به Stripe API
         ↓
Payment Intent برگشتی:
{
  "id": "pi_test_abc123...",
  "amount": 9999,
  "currency": "usd",
  "client_secret": "pi_test_abc123_secret_xyz...",
  "status": "requires_payment_method",
  "metadata": {
    "order_id": "12345",
    "user_id": "67890"
  }
}
```

### متد 3: convertAmountToCents

```go
func convertAmountToCents(amount string) (int64, error) {
    // 1️⃣ اعتبارسنجی
    if strings.TrimSpace(amount) == "" {
        return 0, fmt.Errorf("amount is required")
    }

    // 2️⃣ تبدیل رشته به عدد اعشاری
    value, err := decimal.NewFromString(amount)
    if err != nil {
        return 0, fmt.Errorf("invalid amount format: %w", err)
    }

    // 3️⃣ ضرب در 100 برای تبدیل به سنت
    cents := value.Mul(decimal.NewFromInt(100))
    
    // 4️⃣ تحقق اینکه نتیجه یک عدد صحیح است (حداکثر 2 رقم اعشاری)
    if !cents.IsInteger() {
        return 0, fmt.Errorf("payment amount must have at most two decimal places")
    }

    return cents.IntPart(), nil
}
```

**مثال‌ها:**
```go
convertAmountToCents("99.99")   → 9999 ✅
convertAmountToCents("10.5")    → 1050 ✅
convertAmountToCents("100")     → 10000 ✅
convertAmountToCents("99.999")  → Error ❌ (3 رقم اعشاری)
convertAmountToCents("abc")     → Error ❌ (نامعتبر)
```

### متد 4: VerifyWebhookSignature

```go
func (s *stripeClientImpl) VerifyWebhookSignature(payload []byte, 
    signatureHeader string) (stripe.Event, error) {
    
    // 1️⃣ اعتبارسنجی رمز سری
    if s.webhookSecret == "" {
        return stripe.Event{}, fmt.Errorf("stripe webhook secret is not configured")
    }

    // 2️⃣ تحقق امضا و تبدیل به Event
    return webhook.ConstructEvent(payload, signatureHeader, s.webhookSecret)
}
```

**روند امنیتی:**

```
Stripe Server
    ↓
وب‌هوک درخواست: POST /webhook
Headers:
  Stripe-Signature: t=timestamp,v1=signature
  Content: {...event data...}
    ↓
سرور شما
    ↓
HMAC-SHA256(timestamp.payload, secret)
    ↓
مقایسه با signature فرستاده شده
    ↓
✅ معتبر یا ❌ تقلبی
```

---

## توضیح Payment Service {#payment-service}

### فایل: `payment-service/internal/service/payment_service.go`

```go
type PaymentService struct {
    repo            repository.PaymentRepository  // دیتابیس
    stripeClient    StripeClient                  // کلاینت Stripe
    publisher       sharedMessaging.Publisher     // RabbitMQ
    logger          *logrus.Entry                 // لاگ‌گیری
    defaultCurrency string                         // ارز پیش‌فرض
}
```

### متد: CreatePayment

```go
func (s *PaymentService) CreatePayment(ctx context.Context, 
    req dto.CreatePaymentRequest) (*dto.PaymentResponse, error) {
    
    // 1️⃣ تنظیم ارز پیش‌فرض
    if req.Currency == "" {
        req.Currency = s.defaultCurrency
    }

    // 2️⃣ درخواست Payment Intent از Stripe
    paymentIntent, err := s.stripeClient.CreatePaymentIntent(
        ctx, 
        req.Amount,           // "99.99"
        req.Currency,         // "usd"
        req.OrderID,          // 12345
        req.UserID,           // 67890
        req.PaymentMethodID,  // "" یا "pm_card_visa"
    )
    if err != nil {
        s.logger.WithError(err).Error("stripe create payment intent failed")
        return nil, fmt.Errorf("failed to create payment intent: %w", err)
    }

    // 3️⃣ ذخیره در دیتابیس
    payment, err := s.repo.CreatePayment(ctx, db.CreatePaymentParams{
        OrderID:               req.OrderID,
        UserID:                req.UserID,
        Amount:                req.Amount,
        Currency:              req.Currency,
        StripePaymentIntentID: paymentIntent.ID,
        Status:                "pending",
        FailureReason:         sql.NullString{String: "", Valid: false},
    })
    if err != nil {
        s.logger.WithError(err).Error("create payment record failed")
        return nil, fmt.Errorf("failed to save payment record: %w", err)
    }

    // 4️⃣ بازگرداندن پاسخ
    return &dto.PaymentResponse{
        ID:                    payment.ID,
        OrderID:               payment.OrderID,
        UserID:                payment.UserID,
        Amount:                payment.Amount,
        Currency:              payment.Currency,
        StripePaymentIntentID: payment.StripePaymentIntentID,
        Status:                payment.Status,
        ClientSecret:          paymentIntent.ClientSecret,  // ⭐ اهم‌ترین
        CreatedAt:             payment.CreatedAt.Format(time.RFC3339),
        UpdatedAt:             payment.UpdatedAt.Format(time.RFC3339),
    }, nil
}
```

**جریان کار:**

```
درخواست: POST /payments/create
{
  "order_id": 12345,
  "user_id": 67890,
  "amount": "99.99",
  "currency": "usd"
}
         ↓
PaymentService.CreatePayment()
         ↓
Stripe.CreatePaymentIntent()
         ↓ (Payment Intent ایجاد شد)
ذخیره در دیتابیس
         ↓
پاسخ:
{
  "id": 1,
  "stripe_payment_intent_id": "pi_test_abc123...",
  "client_secret": "pi_test_abc123_secret_xyz...",
  "status": "pending",
  "amount": "99.99"
}
         ↓
کلاینت از client_secret برای تأیید پرداخت استفاده می‌کند
```

### متد: HandleOrderCreated

```go
func (s *PaymentService) HandleOrderCreated(ctx context.Context, 
    event events.OrderCreatedEvent) error {
    
    // 1️⃣ لاگ رویداد
    s.logger.WithFields(logrus.Fields{
        "order_id": event.OrderID,
        "user_id":  event.UserID,
        "amount":   event.Amount,
    }).Info("handling order.created event")

    // 2️⃣ تنظیم ارز
    currency := s.defaultCurrency
    if currency == "" {
        currency = "usd"
    }

    // 3️⃣ ایجاد Payment Intent خودکار
    paymentIntent, err := s.stripeClient.CreatePaymentIntent(
        ctx, 
        event.Amount, 
        currency, 
        event.OrderID, 
        event.UserID, 
        "",  // بدون روش پرداخت از قبل
    )
    if err != nil {
        s.logger.WithError(err).Error("failed to create stripe payment intent for order.created")
        return fmt.Errorf("stripe payment intent creation failed: %w", err)
    }

    // 4️⃣ ذخیره رکورد پرداخت
    _, err = s.repo.CreatePayment(ctx, db.CreatePaymentParams{
        OrderID:               event.OrderID,
        UserID:                event.UserID,
        Amount:                event.Amount,
        Currency:              currency,
        StripePaymentIntentID: paymentIntent.ID,
        Status:                "pending",
        FailureReason:         sql.NullString{String: "", Valid: false},
    })
    if err != nil {
        s.logger.WithError(err).Error("failed to persist payment record for order.created")
        return fmt.Errorf("payment persistence failed: %w", err)
    }

    return nil
}
```

**کاربرد:** هنگامی که سفارش جدید ایجاد می‌شود، Payment Intent خودکار ایجاد می‌شود

### متد: HandleStripeWebhook

```go
func (s *PaymentService) HandleStripeWebhook(ctx context.Context, 
    payload []byte, signature string) error {
    
    // 1️⃣ تحقق امضا و تبدیل به Event
    event, err := s.stripeClient.VerifyWebhookSignature(payload, signature)
    if err != nil {
        s.logger.WithError(err).Warn("stripe webhook signature verification failed")
        return fmt.Errorf("invalid webhook signature: %w", err)
    }

    // 2️⃣ بررسی نوع رویداد
    if event.Type == stripe.EventTypePaymentIntentSucceeded {
        return s.processSucceededPayment(ctx, event)
    }

    if event.Type == stripe.EventTypePaymentIntentPaymentFailed {
        return s.processFailedPayment(ctx, event)
    }

    // 3️⃣ سایر رویدادها را نادیده بگیر
    s.logger.WithField("event_type", event.Type).Info("stripe webhook event ignored")
    return nil
}
```

### متد: processSucceededPayment

```go
func (s *PaymentService) processSucceededPayment(ctx context.Context, 
    event stripe.Event) error {
    
    // 1️⃣ استخراج Payment Intent از event
    var paymentIntent stripe.PaymentIntent
    if err := json.Unmarshal(event.Data.Raw, &paymentIntent); err != nil {
        s.logger.WithError(err).Error("failed to unmarshal payment intent event data")
        return err
    }

    // 2️⃣ جستجو در دیتابیس
    payment, err := s.repo.GetPaymentByIntentID(ctx, paymentIntent.ID)
    if err != nil {
        s.logger.WithError(err).Error("payment record not found for succeeded intent")
        return err
    }

    // 3️⃣ به‌روزرسانی وضعیت به "completed"
    updated, err := s.repo.UpdatePaymentStatus(ctx, payment.ID, "completed", "")
    if err != nil {
        s.logger.WithError(err).Error("failed to update payment status to completed")
        return err
    }

    // 4️⃣ انتشار رویداد موفقیت
    return s.publishPaymentCompleted(ctx, updated.OrderID)
}
```

**جریان:**

```
Stripe Webhook: payment_intent.succeeded
         ↓
HandleStripeWebhook()
         ↓
processSucceededPayment()
         ↓
یافتن رکورد از دیتابیس
         ↓
به‌روزرسانی وضعیت → "completed"
         ↓
انتشار: payment.completed (RabbitMQ)
         ↓
Order Service: دریافت رویداد
         ↓
Order Status → "payment_confirmed"
```

---

## توضیح Payment Handler {#payment-handler}

### فایل: `payment-service/internal/handler/payment_handler.go`

```go
type PaymentHandler struct {
    service *service.PaymentService
    logger  *logrus.Entry
}
```

### متد 1: Health

```go
func (h *PaymentHandler) Health(c *gin.Context) {
    c.JSON(http.StatusOK, dto.APIResponse{
        Success: true, 
        Message: "service is healthy"
    })
}
```

**درخواست:**
```bash
curl http://localhost:8083/health
```

**پاسخ:**
```json
{
  "success": true,
  "message": "service is healthy"
}
```

### متد 2: CreatePayment

```go
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
    // 1️⃣ تجزیه درخواست JSON
    var request dto.CreatePaymentRequest
    if err := c.ShouldBindJSON(&request); err != nil {
        h.logger.WithError(err).Warn("invalid create payment request")
        c.JSON(http.StatusBadRequest, dto.APIResponse{
            Success: false, 
            Error: "invalid request payload"
        })
        return
    }

    // 2️⃣ دریافت user_id از JWT token (از middleware)
    if userID, exists := c.Get("userID"); exists {
        if id, ok := userID.(int64); ok && id > 0 {
            request.UserID = id
        }
    }

    // 3️⃣ فراخوانی Service
    payment, err := h.service.CreatePayment(c.Request.Context(), request)
    if err != nil {
        h.logger.WithError(err).Error("failed to create payment")
        c.JSON(http.StatusInternalServerError, dto.APIResponse{
            Success: false, 
            Error: err.Error()
        })
        return
    }

    // 4️⃣ بازگرداندن پاسخ موفق
    c.JSON(http.StatusCreated, dto.APIResponse{
        Success: true, 
        Message: "payment created", 
        Data: payment
    })
}
```

**درخواست:**
```bash
curl -X POST http://localhost:8083/payments/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGc..." \
  -d '{
    "order_id": 12345,
    "user_id": 67890,
    "amount": "99.99",
    "currency": "usd"
  }'
```

**پاسخ:**
```json
{
  "success": true,
  "message": "payment created",
  "data": {
    "id": 1,
    "order_id": 12345,
    "user_id": 67890,
    "amount": "99.99",
    "currency": "usd",
    "stripe_payment_intent_id": "pi_test_abc123...",
    "status": "pending",
    "client_secret": "pi_test_abc123_secret_xyz...",
    "created_at": "2026-05-24T12:34:56Z",
    "updated_at": "2026-05-24T12:34:56Z"
  }
}
```

### متد 3: GetPaymentByID

```go
func (h *PaymentHandler) GetPaymentByID(c *gin.Context) {
    // 1️⃣ استخراج و تبدیل ID
    id, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil || id <= 0 {
        c.JSON(http.StatusBadRequest, dto.APIResponse{
            Success: false, 
            Error: "invalid payment id"
        })
        return
    }

    // 2️⃣ دریافت از Service
    payment, err := h.service.GetPaymentByID(c.Request.Context(), id)
    if err != nil {
        h.logger.WithError(err).Error("failed to lookup payment by id")
        c.JSON(http.StatusNotFound, dto.APIResponse{
            Success: false, 
            Error: "payment not found"
        })
        return
    }

    // 3️⃣ بازگرداندن
    c.JSON(http.StatusOK, dto.APIResponse{
        Success: true, 
        Message: "payment retrieved", 
        Data: payment
    })
}
```

**درخواست:**
```bash
curl -H "Authorization: Bearer eyJhbGc..." \
  http://localhost:8083/payments/1
```

### متد 4: GetPaymentByOrderID

```go
func (h *PaymentHandler) GetPaymentByOrderID(c *gin.Context) {
    // 1️⃣ استخراج Order ID
    orderID, err := strconv.ParseInt(c.Param("orderId"), 10, 64)
    if err != nil || orderID <= 0 {
        c.JSON(http.StatusBadRequest, dto.APIResponse{
            Success: false, 
            Error: "invalid order id"
        })
        return
    }

    // 2️⃣ دریافت پرداخت مرتبط با سفارش
    payment, err := h.service.GetPaymentByOrderID(c.Request.Context(), orderID)
    if err != nil {
        h.logger.WithError(err).Error("failed to lookup payment by order id")
        c.JSON(http.StatusNotFound, dto.APIResponse{
            Success: false, 
            Error: "payment not found"
        })
        return
    }

    // 3️⃣ بازگرداندن
    c.JSON(http.StatusOK, dto.APIResponse{
        Success: true, 
        Message: "payment retrieved", 
        Data: payment
    })
}
```

**درخواست:**
```bash
curl -H "Authorization: Bearer eyJhbGc..." \
  http://localhost:8083/payments/order/12345
```

### متد 5: Webhook

```go
func (h *PaymentHandler) Webhook(c *gin.Context) {
    // 1️⃣ خواندن body خام
    rawBody, err := io.ReadAll(c.Request.Body)
    if err != nil {
        h.logger.WithError(err).Error("failed to read webhook request body")
        c.JSON(http.StatusBadRequest, dto.APIResponse{
            Success: false, 
            Error: "invalid webhook payload"
        })
        return
    }

    // 2️⃣ دریافت امضا
    signature := c.GetHeader("Stripe-Signature")
    if signature == "" {
        c.JSON(http.StatusBadRequest, dto.APIResponse{
            Success: false, 
            Error: "missing stripe signature header"
        })
        return
    }

    // 3️⃣ پردازش وب‌هوک
    if err := h.service.HandleStripeWebhook(c.Request.Context(), rawBody, signature); err != nil {
        h.logger.WithError(err).Warn("failed to process stripe webhook")
        c.JSON(http.StatusBadRequest, dto.APIResponse{
            Success: false, 
            Error: err.Error()
        })
        return
    }

    // 4️⃣ تأیید دریافت
    c.JSON(http.StatusOK, dto.APIResponse{
        Success: true, 
        Message: "webhook processed"
    })
}
```

**درخواست Stripe:**
```bash
curl -X POST http://localhost:8083/payments/webhook \
  -H "Content-Type: application/json" \
  -H "Stripe-Signature: t=1234567890,v1=abcd123..." \
  -d '{
    "id": "evt_test_123",
    "type": "payment_intent.succeeded",
    "data": {
      "object": {
        "id": "pi_test_abc123...",
        "amount": 9999,
        "status": "succeeded"
      }
    }
  }'
```

---

## جریان کار پرداخت {#جریان}

### سناریو 1: پرداخت بدون روش پرداخت قبلی

```
فرونت‌اند
    │
    ├─ POST /payments/create
    │  {
    │    "order_id": 12345,
    │    "amount": "99.99",
    │    "currency": "usd"
    │  }
    │
    ▼
Payment Handler
    │
    ├─ CreatePayment()
    │
    ▼
Payment Service
    │
    ├─ stripeClient.CreatePaymentIntent()
    │   └─ مبلغ: 9999 سنت
    │   └─ بدون روش پرداخت
    │   └─ Status: requires_payment_method
    │
    ▼
Stripe API
    │
    └─ Payment Intent ایجاد شد:
       {
         "id": "pi_test_abc123",
         "client_secret": "pi_test_...",
         "status": "requires_payment_method"
       }
    │
    ▼
ذخیره در دیتابیس
    │
    ▼
Response: client_secret + payment_id
    │
    ▼
فرونت‌اند
    │
    ├─ Stripe.js استفاده می‌کند
    │   client_secret برای نمایش فرم پرداخت
    │
    ├─ کاربر اطلاعات کارت را وارد می‌کند
    │
    ├─ confirmCardPayment(client_secret)
    │
    ▼
Stripe
    │
    ├─ پردازش پرداخت
    │
    ├─ اگر موفق: webhook درخواست
    │   payment_intent.succeeded
    │
    ▼
سرور شما
    │
    ├─ POST /payments/webhook
    │
    ├─ تحقق امضا
    │
    ├─ processSucceededPayment()
    │
    ├─ به‌روزرسانی دیتابیس
    │   Status: pending → completed
    │
    ├─ انتشار رویداد
    │   RabbitMQ: payment.completed
    │
    ▼
Order Service
    │
    ├─ دریافت payment.completed
    │
    └─ تأیید سفارش
```

### سناریو 2: پرداخت با روش پرداخت ثبت‌شده

```
فرونت‌اند
    │
    ├─ POST /payments/create
    │  {
    │    "order_id": 12345,
    │    "amount": "99.99",
    │    "payment_method_id": "pm_card_visa"  ← روش پرداخت قبلی
    │  }
    │
    ▼
Payment Service
    │
    ├─ stripeClient.CreatePaymentIntent()
    │   └─ paymentMethodID معین
    │   └─ confirm=true
    │   └─ فوراً پرداخت شروع می‌شود
    │
    ▼
Stripe
    │
    ├─ پردازش خودکار
    │
    └─ webhook: payment_intent.succeeded
        (یا payment_intent.payment_failed)
    │
    ▼
سرور شما (همانند بالا)
```

---

## مثال‌های عملی {#مثال‌ها}

### مثال 1: تنظیم اولیه

```go
package main

import (
    "payment-service/internal/stripe"
)

func main() {
    // 1️⃣ ایجاد کلاینت Stripe
    client := stripe.NewClient(
        "sk_test_abc123...",      // Secret Key
        "whsec_xyz789...",         // Webhook Secret
    )

    // 2️⃣ ایجاد Payment Intent
    intent, err := client.CreatePaymentIntent(
        context.Background(),
        "99.99",                   // مبلغ
        "usd",                      // ارز
        12345,                      // Order ID
        67890,                      // User ID
        "",                         // بدون روش پرداخت
    )
    if err != nil {
        log.Fatal(err)
    }

    println("Payment Intent ID:", intent.ID)
    println("Client Secret:", intent.ClientSecret)
}
```

### مثال 2: تحقق وب‌هوک

```go
func handleWebhook(payload []byte, signature string) {
    event, err := client.VerifyWebhookSignature(payload, signature)
    if err != nil {
        println("Invalid signature!")
        return
    }

    if event.Type == "payment_intent.succeeded" {
        println("Payment succeeded!")
    }
}
```

### مثال 3: تبدیل مبلغ

```go
// "$99.99" → 9999 سنت
amountCents, _ := convertAmountToCents("99.99")
println(amountCents)  // Output: 9999

// Stripe API: Amount = 9999
// نمایش کاربر: $99.99
```

### مثال 4: درخواست cURL کامل

```bash
# 1️⃣ ایجاد پرداخت
curl -X POST http://localhost:8083/payments/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGc..." \
  -d '{
    "order_id": 12345,
    "user_id": 67890,
    "amount": "99.99",
    "currency": "usd"
  }' | jq .

# پاسخ:
# {
#   "success": true,
#   "data": {
#     "id": 1,
#     "client_secret": "pi_test_abc123_secret_xyz...",
#     "status": "pending"
#   }
# }

# 2️⃣ دریافت پرداخت
curl -H "Authorization: Bearer eyJhbGc..." \
  http://localhost:8083/payments/1 | jq .

# 3️⃣ دریافت براساس سفارش
curl -H "Authorization: Bearer eyJhbGc..." \
  http://localhost:8083/payments/order/12345 | jq .
```

---

## اصطلاحات مهم

| اصطلاح | معنی |
|-------|-----|
| **Payment Intent** | درخواست پرداخت در Stripe |
| **Client Secret** | رمز محرمانه برای فرونت‌اند |
| **Webhook** | اطلاع‌رسانی واقعی‌وقت از Stripe |
| **Amount** | مبلغ پرداخت (مثل $99.99) |
| **Currency** | ارز (usd، eur، gbp) |
| **Metadata** | اطلاعات اضافی (Order ID، User ID) |
| **Confirm** | تأیید خودکار پرداخت |
| **HMAC** | الگوریتم امنیتی برای امضای وب‌هوک |

---

## خلاصه

```
┌─────────────────────────────────┐
│    1. SetupStripeClient         │
│    sk_test_..., whsec_...       │
└────────────┬────────────────────┘
             │
┌────────────▼────────────────────┐
│    2. CreatePaymentIntent       │
│    amount, currency, metadata   │
└────────────┬────────────────────┘
             │
┌────────────▼────────────────────┐
│    3. SaveToDatabase            │
│    Status: pending              │
└────────────┬────────────────────┘
             │
┌────────────▼────────────────────┐
│    4. ReturnClientSecret        │
│    to Frontend                  │
└────────────┬────────────────────┘
             │
┌────────────▼────────────────────┐
│    5. Frontend: confirmPayment   │
│    Stripe.js                    │
└────────────┬────────────────────┘
             │
┌────────────▼────────────────────┐
│    6. StripeWebhook             │
│    payment_intent.succeeded     │
└────────────┬────────────────────┘
             │
┌────────────▼────────────────────┐
│    7. UpdateDatabase            │
│    Status: completed            │
└────────────┬────────────────────┘
             │
┌────────────▼────────────────────┐
│    8. PublishEvent              │
│    payment.completed → Order    │
└─────────────────────────────────┘
```

---

برای سؤالات بیشتر یا تفاصیل بیشتر، می‌توانید به [Stripe Documentation](https://stripe.com/docs) مراجعه کنید.
