import type { AdAccount, AdGroup, Campaign, SubAccount } from "./ghl.js";

export function demoLocations(): SubAccount[] {
  return [
    { id: "loc-demo-1", name: "Apex Dental Clinics" },
    { id: "loc-demo-2", name: "Summit Roofing Co." },
    { id: "loc-demo-3", name: "Bella Medi-Spa" },
    { id: "loc-demo-4", name: "IronGate Fitness" },
    { id: "loc-demo-5", name: "NovaLaw Injury Group" },
  ];
}

export function demoAdAccounts(_loc: string): AdAccount[] {
  return [
    { id: "act-g-9001", name: "Apex Dental — Google Ads", type: "google", status: "CONNECTED", balance: 1250.0, currency: "USD", dailyBudget: 120, lifetimeSpend: 18422.55, ownerLocation: "Apex Dental Clinics" },
    { id: "act-fb-4402", name: "Summit Roofing — Meta Ads", type: "facebook", status: "CONNECTED", balance: 640.3, currency: "USD", dailyBudget: 75, lifetimeSpend: 9811.2, ownerLocation: "Summit Roofing Co." },
    { id: "act-fb-4409", name: "Bella Medi-Spa — Meta Ads", type: "facebook", status: "CONNECTED", balance: 2210.0, currency: "USD", dailyBudget: 200, lifetimeSpend: 27350.75, ownerLocation: "Bella Medi-Spa" },
    { id: "act-tt-7781", name: "IronGate — TikTok Ads", type: "tiktok", status: "NEEDS_REAUTH", balance: 0, currency: "USD", dailyBudget: 50, lifetimeSpend: 3120.4, ownerLocation: "IronGate Fitness" },
    { id: "act-li-5510", name: "NovaLaw — LinkedIn B2B", type: "linkedin", status: "CONNECTED", balance: 1800.0, currency: "USD", dailyBudget: 90, lifetimeSpend: 6420.15, ownerLocation: "NovaLaw Injury Group" },
    { id: "act-g-9010", name: "NovaLaw — Google Search", type: "google", status: "CONNECTED", balance: 5400.0, currency: "USD", dailyBudget: 300, lifetimeSpend: 41208.9, ownerLocation: "NovaLaw Injury Group" },
  ];
}

export function demoAllCampaigns(): Campaign[] {
  return [
    { id: "cmp-1001", name: "Emergency Dental — Search", adAccountId: "act-g-9001", adAccountName: "Apex Dental — Google Ads", platform: "google", status: "ACTIVE", objective: "Leads", dailyBudget: 80, lifetimeBudget: 0, spend: 4210.55, impressions: 184000, clicks: 3920, leads: 214, appointments: 96, pipelineValue: 58200, roi: 13.8, startDate: "2026-08-01", endDate: "", tags: ["dental", "search", "hot"], locationId: "loc-demo-1", locationName: "Apex Dental Clinics" },
    { id: "cmp-1002", name: "Implants Promo — Display", adAccountId: "act-g-9001", adAccountName: "Apex Dental — Google Ads", platform: "google", status: "PAUSED", objective: "Leads", dailyBudget: 40, lifetimeBudget: 0, spend: 1120.1, impressions: 96000, clicks: 840, leads: 31, appointments: 9, pipelineValue: 12400, roi: 11.1, startDate: "2026-07-15", endDate: "2026-09-30", tags: ["dental", "display"], locationId: "loc-demo-1", locationName: "Apex Dental Clinics" },
    { id: "cmp-2001", name: "Storm Damage Leads — Meta", adAccountId: "act-fb-4402", adAccountName: "Summit Roofing — Meta Ads", platform: "facebook", status: "ACTIVE", objective: "Leads", dailyBudget: 75, lifetimeBudget: 0, spend: 3311.2, impressions: 412000, clicks: 6100, leads: 178, appointments: 61, pipelineValue: 84500, roi: 25.5, startDate: "2026-09-01", endDate: "", tags: ["roofing", "seasonal"], locationId: "loc-demo-2", locationName: "Summit Roofing Co." },
    { id: "cmp-3001", name: "Botox Offer — IG Reels", adAccountId: "act-fb-4409", adAccountName: "Bella Medi-Spa — Meta Ads", platform: "facebook", status: "ACTIVE", objective: "Bookings", dailyBudget: 150, lifetimeBudget: 0, spend: 6720.75, impressions: 890000, clicks: 14200, leads: 402, appointments: 231, pipelineValue: 96300, roi: 14.3, startDate: "2026-08-20", endDate: "", tags: ["medspa", "reels", "viral"], locationId: "loc-demo-3", locationName: "Bella Medi-Spa" },
    { id: "cmp-3002", name: "Retargeting — Cart Abandon", adAccountId: "act-fb-4409", adAccountName: "Bella Medi-Spa — Meta Ads", platform: "facebook", status: "ACTIVE", objective: "Purchase", dailyBudget: 50, lifetimeBudget: 0, spend: 980.0, impressions: 64000, clicks: 2100, leads: 58, appointments: 0, pipelineValue: 7100, roi: 7.2, startDate: "2026-09-10", endDate: "", tags: ["retarget"], locationId: "loc-demo-3", locationName: "Bella Medi-Spa" },
    { id: "cmp-4001", name: "Gym Challenge — TikTok", adAccountId: "act-tt-7781", adAccountName: "IronGate — TikTok Ads", platform: "tiktok", status: "DRAFT", objective: "Leads", dailyBudget: 50, lifetimeBudget: 0, spend: 0, impressions: 0, clicks: 0, leads: 0, appointments: 0, pipelineValue: 0, roi: 0, startDate: "2026-10-25", endDate: "", tags: ["fitness", "challenge"], locationId: "loc-demo-4", locationName: "IronGate Fitness" },
    { id: "cmp-6001", name: "B2B Referral Partners — LinkedIn", adAccountId: "act-li-5510", adAccountName: "NovaLaw — LinkedIn B2B", platform: "linkedin", status: "ACTIVE", objective: "Leads", dailyBudget: 90, lifetimeBudget: 0, spend: 6420.15, impressions: 42000, clicks: 1180, leads: 44, appointments: 18, pipelineValue: 61000, roi: 9.5, startDate: "2026-09-05", endDate: "", tags: ["b2b", "linkedin"], locationId: "loc-demo-5", locationName: "NovaLaw Injury Group" },
    { id: "cmp-5001", name: "PI Search — Car Accidents", adAccountId: "act-g-9010", adAccountName: "NovaLaw — Google Search", platform: "google", status: "ACTIVE", objective: "Leads", dailyBudget: 300, lifetimeBudget: 0, spend: 12040.9, impressions: 98000, clicks: 4410, leads: 132, appointments: 74, pipelineValue: 342000, roi: 28.4, startDate: "2026-06-01", endDate: "", tags: ["legal", "pii", "high-value"], locationId: "loc-demo-5", locationName: "NovaLaw Injury Group" },
    { id: "cmp-5002", name: "Brand — YouTube Bumpers", adAccountId: "act-g-9010", adAccountName: "NovaLaw — Google Search", platform: "google", status: "COMPLETED", objective: "Awareness", dailyBudget: 60, lifetimeBudget: 0, spend: 2160.0, impressions: 1250000, clicks: 3100, leads: 12, appointments: 3, pipelineValue: 9000, roi: 4.2, startDate: "2026-05-01", endDate: "2026-07-31", tags: ["brand", "video"], locationId: "loc-demo-5", locationName: "NovaLaw Injury Group" },
  ];
}

export function demoCampaigns(loc: string): Campaign[] {
  const all = demoAllCampaigns();
  if (!loc) return all;
  return all.filter((c) => c.locationId === loc);
}

export function demoAdGroups(campaignID: string): AdGroup[] {
  return [
    { id: "ag-1", campaignId: campaignID, name: "High Intent Keywords", status: "ACTIVE", targeting: "Search terms: dentist near me, emergency tooth pain", budgetShare: 60, spend: 2526.33, results: 128 },
    { id: "ag-2", campaignId: campaignID, name: "Broad Match + AI Max", status: "ACTIVE", targeting: "Broad, radius 25mi, ages 25-65", budgetShare: 25, spend: 1052.64, results: 54 },
    { id: "ag-3", campaignId: campaignID, name: "Remarketing List", status: "PAUSED", targeting: "Website visitors last 30 days", budgetShare: 15, spend: 631.58, results: 32 },
  ];
}

export function demoSnapshots(_loc: string): Record<string, unknown>[] {
  return [
    { id: "snap-1", name: "Q3 ROAS Snapshot", createdAt: "2026-10-01T09:00:00Z", campaignId: "cmp-1001", spend: 4210.55, leads: 214, pipelineValue: 58200, roi: 13.8 },
    { id: "snap-2", name: "Storm Season Report", createdAt: "2026-09-30T18:20:00Z", campaignId: "cmp-2001", spend: 3311.2, leads: 178, pipelineValue: 84500, roi: 25.5 },
    { id: "snap-3", name: "Medi-Spa Monthly", createdAt: "2026-09-30T17:05:00Z", campaignId: "cmp-3001", spend: 6720.75, leads: 402, pipelineValue: 96300, roi: 14.3 },
  ];
}
