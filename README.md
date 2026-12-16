# FreakinADs — Universal Ads Manager (Android)

Native Android application built with **Kotlin**, **Jetpack Compose**, **Material Design 3**, **Room**, **DataStore**, **Ktor**, and **Firebase AI Logic (Gemini)**.

## Core Modules

- **Agency Dashboard & Client Analytics**: Multi-account KPIs, animated Live Attribution Mesh orbit, 4-stage value flow, AI Portfolio Audit, time-series performance curves, and Spend vs. Pipeline bar charts.
- **Zero-Login AI Ad Studio**: Multi-channel ad copy synthesizer (Google RSA, Meta, TikTok 15s UGC, LinkedIn B2B), Banner preview & Android TTS voiceover audition, USD/BDT (`1:122`) Interactive ROAS & Media Planner, Offer Landing Page builder with in-app preview, and Client Vault.
- **Ad Intelligence Hub**: Multimodal Ad Quality Scorer & Policy Check, Brief/Document Analyzer (PDF/TXT/CSV/Image), multi-turn streaming Ad Strategist Chat, and Voice Brief mic/audio transcriber.
- **Client Order Desk & Bangla QR OCR**: 8-service agency catalog, AI Brief Polisher, `payment_qr` viewer with Gemini Vision OCR for Pathao Pay / bKash / Nagad / Rocket / Upay receipts, 6-stage order tracker, client revision threads, and 5-star delivery confirmation.
- **Campaigns CRUD**: Search/filter campaigns, launch/edit campaigns with targeting controls, pause/activate toggles, and Ad Groups inspector.
- **Operations, Wallet & White-Label Studio**: Ops Fulfillment Console (optional `OPS_TOKEN` lock, hidden internal checklists, AI Ops Co-Pilot), FreakinWallet USD/BDT converter, Platform Health probes, White-Label Brand Studio, and optional GoHighLevel live API connector.

## Configuration

- Optional connector tokens (`GHL_TOKEN`, `GHL_LOCATION_ID`, `GHL_BASE_URL`, `OPS_TOKEN`) can be configured via the **Secrets panel in AI Studio** (mapped to `BuildConfig` at build time) or inside **Ops Hub → Branding & GHL** at runtime. Leave empty to run in Instant Demo Mode.
- Gemini AI requests run through **Firebase AI Logic** (`com.google.firebase:firebase-ai`) protected by Firebase App Check without requiring any user sign-in or `GEMINI_API_KEY`.
