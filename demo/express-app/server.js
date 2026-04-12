// Minimal Express app demonstrating @ffarinas/x402-middleware.
//
// ── HOW TO RUN (for the video demo) ─────────────────────────────
//
//   # One-time setup (before recording):
//   cd middleware/node && npm install && npm run build
//
//   # Demo flow:
//   cd demo/express-app
//   npm install                      # pulls in middleware via file: link
//   npx x402-init                    # interactive setup, writes .env
//   node server.js                   # starts on http://localhost:3000
//
//   # Verify from another terminal:
//   curl http://localhost:3000/api/catalog
//   curl -X POST http://localhost:3000/api/sentiment \
//     -H "Content-Type: application/json" \
//     -d '{"topic":"stellar"}'
//   # → HTTP 402 Payment Required with accepts[]
//
// ── What it shows ────────────────────────────────────────────────
//
// Three pieces of the library wired up in ~30 lines of Express:
//
//   1. x402({ price }) — paywall middleware on /api/sentiment
//   2. sep10Auth.routes() — SEP-10 wallet sign-in at /api/auth/*
//   3. dashboard.mount() — embedded operator dashboard at /x402/dashboard
//
// After making a paid call, open http://localhost:3000/x402/dashboard
// and sign in with Freighter to see the revenue + recent calls.

const express = require("express");
const crypto = require("node:crypto");
const { Keypair } = require("@stellar/stellar-sdk");
const { x402, sep10Auth, dashboard } = require("@ffarinas/x402-middleware");

// ── Env loading ─────────────────────────────────────────────────
// In a real app you'd use dotenv; here we just read process.env.
// The `npx x402-init` command writes everything to .env; load it
// manually since this example stays framework-free.
try {
  require("node:fs")
    .readFileSync(".env", "utf-8")
    .split(/\r?\n/)
    .forEach((line) => {
      const m = line.match(/^([A-Z0-9_]+)=(.*)$/);
      if (m && !process.env[m[1]]) process.env[m[1]] = m[2];
    });
} catch {
  /* .env optional — fall through to ephemeral generation below */
}

// Ephemeral fallbacks if the user hasn't run `npx x402-init` yet.
// This keeps the demo running even without setup, though the agent
// wallet handoff / SEP-10 signing won't work without a real key.
if (!process.env.SEP10_SERVER_SIGNING_KEY) {
  const kp = Keypair.random();
  process.env.SEP10_SERVER_SIGNING_KEY = kp.secret();
  process.env.SEP10_SERVER_ADDRESS = kp.publicKey();
  console.warn("[demo] ⚠ SEP10_SERVER_SIGNING_KEY not set — generated ephemeral keypair");
}
if (!process.env.X402_JWT_SECRET) {
  process.env.X402_JWT_SECRET = crypto.randomBytes(32).toString("hex");
}
if (!process.env.X402_TREASURY_ADDRESS) {
  // Use the hackathon production treasury by default so the demo's
  // 402 challenge shows a real on-chain address.
  process.env.X402_TREASURY_ADDRESS =
    "GAVHN4KJJY7XQCUR3TF3ZPCKJTDEDB5OZXTDCFIWJWLPRP4LMMQ75TX5";
}

const app = express();
app.use(express.json());

// ── (1) SEP-10 wallet auth ──────────────────────────────────────
// Auto-registers GET /api/auth/challenge + POST /api/auth/token.
app.use(sep10Auth.routes());

// ── (2) Embedded operator dashboard ─────────────────────────────
// Serves /x402/dashboard (HTML + Freighter login) and /x402/stats
// (JWT-protected JSON endpoint).
dashboard.mount(app);

// ── (3) Public catalog — not part of the library, just for agents ─
app.get("/api/catalog", (_req, res) => {
  res.json({
    catalog: [
      {
        endpoint: "sentiment",
        method: "POST",
        path: "/api/sentiment",
        price_usdc: 0.05,
        description: "Sentiment analysis on any topic (local demo handler)",
        network: "stellar:pubnet",
        pay_to: process.env.X402_TREASURY_ADDRESS,
        asset_code: "USDC",
      },
    ],
  });
});

// ── (4) Paid endpoint — one middleware line ─────────────────────
app.post(
  "/api/sentiment",
  x402({ price: 0.05, description: "sentiment" }),
  (req, res) => {
    const topic = req.body?.topic ?? "unknown";
    // Your handler runs AFTER payment is verified. The x402 middleware
    // has already settled the payment with the OZ facilitator by this
    // point (or accepted a dry-run stub). You do whatever business
    // logic you want here — call OpenAI, query a database, whatever.
    res.json({
      topic,
      sentiment: "positive",
      score: 0.82,
      summary: `Local demo analysis of "${topic}". Paying agent: ${req.x402?.payer ?? "(none)"}.`,
      keywords: ["demo", "local", "x402"],
      paidBy: req.x402?.payer,
      amountUsdc: req.x402?.amount,
    });
  },
);

// ── Start ────────────────────────────────────────────────────────
const PORT = Number(process.env.PORT ?? 3000);
app.listen(PORT, () => {
  console.log();
  console.log("  ╔════════════════════════════════════════════════════════════╗");
  console.log("  ║  x402 Express demo                                          ║");
  console.log("  ╚════════════════════════════════════════════════════════════╝");
  console.log();
  console.log(`  Server:     http://localhost:${PORT}`);
  console.log(`  Catalog:    http://localhost:${PORT}/api/catalog`);
  console.log(`  Paywall:    POST http://localhost:${PORT}/api/sentiment`);
  console.log(`  Dashboard:  http://localhost:${PORT}/x402/dashboard`);
  console.log();
  console.log("  Try it:");
  console.log(`    curl -X POST http://localhost:${PORT}/api/sentiment \\`);
  console.log(`      -H "Content-Type: application/json" \\`);
  console.log(`      -d '{"topic":"stellar"}'`);
  console.log("    → HTTP 402 Payment Required");
  console.log();
});
