# ربات ساده تلگرام: Go + Webhook + Cloudflare Workers (امکان‌سنجی)

کاری که می‌کند: کاربر `/start` می‌زند و یک پیام ساده برمی‌گردد. هر پیام دیگری بی‌صدا نادیده گرفته می‌شود.

- **Go** با `net/http` و کتابخانه `workers-go`، کامپایل‌شده به WASM
- **Webhook** با secret (`X-Telegram-Bot-Api-Secret-Token`)؛ اگر secret تنظیم نشده باشد، ۵۰۰ می‌دهد (بسته می‌ماند)
- جواب به‌صورت **پاسخ مستقیم Webhook** برمی‌گردد، پس **توکن ربات داخل Worker لازم نیست**

## ساختار
```
handler.go       منطق ربات (net/http خالص؛ قابل تست)
handler_test.go  تست‌ها (go test)
main_worker.go   ورودی Cloudflare (WASM)
main_local.go    ورودی اجرای عادی
build/           worker.mjs + app.wasm (از قبل ساخته‌شده و commit می‌شود)
wrangler.toml    تنظیمات Worker
```

## ۱) تست محلی
```bash
go test ./...
WEBHOOK_SECRET=test go run .
curl localhost:8080/webhook -H 'X-Telegram-Bot-Api-Secret-Token: test' \
  -d '{"message":{"chat":{"id":1},"text":"/start"}}'
```

## ۲) Deploy از طریق GitHub (بدون CLI)
1. همین پوشه را در یک مخزن GitHub بگذار (پوشه `build/` هم باید commit شود).
2. داشبورد Cloudflare ← Workers & Pages ← Create ← **Import a repository**.
3. **نام Worker در داشبورد باید دقیقاً `start-bot-go` باشد** (برابر `name` در `wrangler.toml`)، وگرنه Build هشدار mismatch می‌دهد. Deploy command همان پیش‌فرض `npx wrangler deploy` بماند.
4. بعد از اولین Deploy: Worker ← Settings ← Variables and Secrets ← یک **Secret** با نام `WEBHOOK_SECRET` و مقدار تصادفی (فقط حروف انگلیسی، عدد، `_` و `-`).
5. ثبت Webhook (مرورگر هم کافی است):
```
https://api.telegram.org/bot<TOKEN>/setWebhook?url=https://start-bot-go.<subdomain>.workers.dev/webhook&secret_token=<همان WEBHOOK_SECRET>
```
6. در تلگرام `/start` بزن. بررسی وضعیت: `https://api.telegram.org/bot<TOKEN>/getWebhookInfo`

### Deploy با CLI
```bash
npm install
npx wrangler login
npx wrangler deploy
npx wrangler secret put WEBHOOK_SECRET
```

## بازسازی WASM
```bash
npm install
npm run build       # نیاز به Go (نسخه 1.22 یا بالاتر)
```
اگر می‌خواهی Cloudflare خودش بسازد (Build image شامل Go است)، بلوک `[build]` را در `wrangler.toml` از حالت کامنت دربیاور. توجه: `wasm_exec.js` باید با نسخه Go‌ای که `app.wasm` را ساخته هماهنگ باشد؛ `npm run build` هر دو را با هم می‌سازد.

## نتیجه امکان‌سنجی
- WASM این ربات: **۴٫۴۴ MB خام و ۱٫۲۲ MB فشرده (gzip)**. سقف پلن رایگان ۳ MB فشرده است.
- روی workerd محلی تست شد: `/start` جواب درست داد، secret اشتباه یا نبود ← ۴۰۱، پیام دیگر ← ۲۰۰ خالی.
- **ریسک اندازه‌گیری‌نشده:** `workers-go` برای **هر درخواست** یک نمونه جدید از WASM می‌سازد. در تست محلی هر درخواست حدود ۱۷ تا ۳۷ میلی‌ثانیه (زمان کل شامل curl) طول کشید. پلن رایگان سقف **۱۰ ms زمان CPU** دارد، پس ممکن است خطای `1102` ببینی. اگر دیدی: پلن Paid، یا قالب TinyGo (حجم و زمان راه‌اندازی کمتر)، یا نسخه JavaScript.
