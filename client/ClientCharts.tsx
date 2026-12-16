import React, { useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import {
  Area,
  Bar,
  BarChart,
  CartesianGrid,
  ComposedChart,
  Legend,
  Line,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

export interface TimeSeriesPoint {
  date: string;
  label: string;
  impressions: number;
  clicks: number;
  conversions: number;
  spend: number;
  pipeline: number;
  ctr: number;
  cvr: number;
}

export interface CampaignBarItem {
  name: string;
  spend: number;
  pipeline: number;
  conversions: number;
}

interface TimeSeriesChartProps {
  data: TimeSeriesPoint[];
  primaryColor?: string;
  accentColor?: string;
}

interface SpendPipelineChartProps {
  data: CampaignBarItem[];
  primaryColor?: string;
  accentColor?: string;
}

function fmtCompact(val: number): string {
  if (val >= 1_000_000) return `${(val / 1_000_000).toFixed(1)}M`;
  if (val >= 1_000) return `${(val / 1_000).toFixed(1)}k`;
  return String(Math.round(val));
}

function fmtCurrency(val: number): string {
  return "$" + Number(val || 0).toLocaleString("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

interface CustomTooltipPayloadItem {
  name?: string;
  value?: number;
  color?: string;
  dataKey?: string;
  payload?: TimeSeriesPoint;
}

function TimeSeriesTooltip({
  active,
  payload,
  label,
}: {
  active?: boolean;
  payload?: CustomTooltipPayloadItem[];
  label?: string;
}) {
  if (!active || !payload || payload.length === 0) return null;
  const pt = payload[0]?.payload;
  return (
    <div
      style={{
        background: "rgba(16, 21, 34, 0.96)",
        border: "1px solid rgba(148, 163, 184, 0.24)",
        borderRadius: "10px",
        padding: "10px 12px",
        boxShadow: "0 12px 32px rgba(0, 0, 0, 0.45)",
        fontSize: "12px",
        color: "#F8FAFC",
        minWidth: "190px",
        fontVariantNumeric: "tabular-nums",
      }}
    >
      <div style={{ fontWeight: 700, marginBottom: "6px", color: "#E2E8F0" }}>
        {pt?.date ? `${label} (${pt.date})` : label}
      </div>
      <div style={{ display: "flex", flexDirection: "column", gap: "4px" }}>
        <div style={{ display: "flex", justifyContent: "space-between", gap: "14px" }}>
          <span style={{ color: "#38BDF8" }}>Impressions</span>
          <b>{Number(pt?.impressions ?? 0).toLocaleString()}</b>
        </div>
        <div style={{ display: "flex", justifyContent: "space-between", gap: "14px" }}>
          <span style={{ color: "#A855F7" }}>Clicks</span>
          <b>{Number(pt?.clicks ?? 0).toLocaleString()}</b>
        </div>
        <div style={{ display: "flex", justifyContent: "space-between", gap: "14px" }}>
          <span style={{ color: "#4ADE80" }}>Conversions</span>
          <b>{Number(pt?.conversions ?? 0).toLocaleString()}</b>
        </div>
        <div style={{ display: "flex", justifyContent: "space-between", gap: "14px" }}>
          <span style={{ color: "#FF7E5F" }}>Ad Spend</span>
          <b>{fmtCurrency(pt?.spend ?? 0)}</b>
        </div>
        <div
          style={{
            borderTop: "1px solid rgba(148, 163, 184, 0.16)",
            marginTop: "4px",
            paddingTop: "4px",
            display: "flex",
            justifyContent: "space-between",
            color: "#94A3B8",
            fontSize: "11px",
          }}
        >
          <span>CTR {Number(pt?.ctr ?? 0).toFixed(2)}%</span>
          <span>CVR {Number(pt?.cvr ?? 0).toFixed(2)}%</span>
        </div>
      </div>
    </div>
  );
}

function ClientTimeSeriesChart({ data, primaryColor, accentColor }: TimeSeriesChartProps) {
  const [showImp, setShowImp] = useState(true);
  const [showClicks, setShowClicks] = useState(true);
  const [showConv, setShowConv] = useState(true);
  const [showSpend, setShowSpend] = useState(false);

  const hasAnyActivity = data.some((d) => d.impressions > 0 || d.clicks > 0 || d.conversions > 0 || d.spend > 0);
  const cImp = accentColor || "#38BDF8";
  const cClk = primaryColor || "#A855F7";
  const cConv = "#4ADE80";
  const cSpend = "#FF7E5F";

  if (!data.length || !hasAnyActivity) {
    return (
      <div
        style={{
          height: "250px",
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          justifyContent: "center",
          color: "#94A3B8",
          fontSize: "13px",
          textAlign: "center",
          padding: "16px",
        }}
      >
        <div style={{ fontWeight: 600, color: "#F8FAFC", marginBottom: "4px" }}>
          No time-series delivery data yet
        </div>
        <div>Select active campaigns with spend or launch a campaign to track daily metrics over time.</div>
      </div>
    );
  }

  const toggleBtnStyle = (active: boolean, color: string): React.CSSProperties => ({
    display: "inline-flex",
    alignItems: "center",
    gap: "6px",
    padding: "4px 10px",
    borderRadius: "6px",
    border: active ? `1px solid ${color}66` : "1px solid rgba(148,163,184,0.16)",
    background: active ? `${color}1A` : "transparent",
    color: active ? "#F8FAFC" : "#94A3B8",
    fontSize: "11.5px",
    fontWeight: 600,
    cursor: "pointer",
    whiteSpace: "nowrap",
  });

  return (
    <div>
      <div style={{ display: "flex", alignItems: "center", gap: "8px", flexWrap: "wrap", marginBottom: "10px" }}>
        <button type="button" style={toggleBtnStyle(showImp, cImp)} onClick={() => setShowImp((v) => !v)}>
          <span style={{ width: 8, height: 8, borderRadius: 2, background: cImp }} />
          Impressions
        </button>
        <button type="button" style={toggleBtnStyle(showClicks, cClk)} onClick={() => setShowClicks((v) => !v)}>
          <span style={{ width: 8, height: 8, borderRadius: 2, background: cClk }} />
          Clicks
        </button>
        <button type="button" style={toggleBtnStyle(showConv, cConv)} onClick={() => setShowConv((v) => !v)}>
          <span style={{ width: 8, height: 8, borderRadius: 2, background: cConv }} />
          Conversions
        </button>
        <button type="button" style={toggleBtnStyle(showSpend, cSpend)} onClick={() => setShowSpend((v) => !v)}>
          <span style={{ width: 8, height: 8, borderRadius: 2, background: cSpend }} />
          Spend ($)
        </button>
      </div>

      <div style={{ width: "100%", height: "260px" }}>
        <ResponsiveContainer width="100%" height="100%">
          <ComposedChart data={data} margin={{ top: 8, right: 10, left: -6, bottom: 0 }}>
            <defs>
              <linearGradient id="fadImpGrad" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor={cImp} stopOpacity={0.32} />
                <stop offset="95%" stopColor={cImp} stopOpacity={0.02} />
              </linearGradient>
              <linearGradient id="fadClkGrad" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor={cClk} stopOpacity={0.28} />
                <stop offset="95%" stopColor={cClk} stopOpacity={0.02} />
              </linearGradient>
            </defs>
            <CartesianGrid stroke="rgba(148, 163, 184, 0.1)" vertical={false} />
            <XAxis
              dataKey="label"
              tick={{ fill: "#94A3B8", fontSize: 11 }}
              axisLine={{ stroke: "rgba(148, 163, 184, 0.16)" }}
              tickLine={false}
              minTickGap={18}
            />
            <YAxis
              yAxisId="left"
              tickFormatter={fmtCompact}
              tick={{ fill: "#94A3B8", fontSize: 11 }}
              axisLine={false}
              tickLine={false}
              width={48}
            />
            <YAxis
              yAxisId="right"
              orientation="right"
              tickFormatter={fmtCompact}
              tick={{ fill: "#94A3B8", fontSize: 11 }}
              axisLine={false}
              tickLine={false}
              width={44}
            />
            <Tooltip content={<TimeSeriesTooltip />} />
            <Legend wrapperStyle={{ fontSize: "11.5px", paddingTop: "6px" }} />
            {showImp && (
              <Area
                yAxisId="left"
                type="monotone"
                dataKey="impressions"
                name="Impressions"
                stroke={cImp}
                strokeWidth={2}
                fill="url(#fadImpGrad)"
                activeDot={{ r: 4 }}
              />
            )}
            {showClicks && (
              <Area
                yAxisId="right"
                type="monotone"
                dataKey="clicks"
                name="Clicks"
                stroke={cClk}
                strokeWidth={2}
                fill="url(#fadClkGrad)"
                activeDot={{ r: 4 }}
              />
            )}
            {showConv && (
              <Line
                yAxisId="right"
                type="monotone"
                dataKey="conversions"
                name="Conversions"
                stroke={cConv}
                strokeWidth={2.5}
                dot={{ r: 2.5, fill: cConv }}
                activeDot={{ r: 5 }}
              />
            )}
            {showSpend && (
              <Line
                yAxisId="right"
                type="monotone"
                dataKey="spend"
                name="Spend ($)"
                stroke={cSpend}
                strokeWidth={2}
                strokeDasharray="4 4"
                dot={false}
              />
            )}
          </ComposedChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}

function SpendPipelineTooltip({
  active,
  payload,
  label,
}: {
  active?: boolean;
  payload?: Array<{ name?: string; value?: number; color?: string }>;
  label?: string;
}) {
  if (!active || !payload || !payload.length) return null;
  return (
    <div
      style={{
        background: "rgba(16, 21, 34, 0.96)",
        border: "1px solid rgba(148, 163, 184, 0.24)",
        borderRadius: "10px",
        padding: "10px 12px",
        fontSize: "12px",
        color: "#F8FAFC",
        fontVariantNumeric: "tabular-nums",
      }}
    >
      <div style={{ fontWeight: 700, marginBottom: "6px" }}>{label}</div>
      {payload.map((entry, idx) => (
        <div key={idx} style={{ display: "flex", justifyContent: "space-between", gap: "14px", marginTop: "2px" }}>
          <span style={{ color: entry.color || "#94A3B8" }}>{entry.name}</span>
          <b>{fmtCurrency(Number(entry.value ?? 0))}</b>
        </div>
      ))}
    </div>
  );
}

function SpendPipelineBarChart({ data, primaryColor, accentColor }: SpendPipelineChartProps) {
  if (!data.length) {
    return (
      <div style={{ height: "210px", display: "flex", alignItems: "center", justifyContent: "center", color: "#94A3B8", fontSize: "12.5px" }}>
        No campaign spend or pipeline data in current filter.
      </div>
    );
  }
  const cSpend = primaryColor || "#A855F7";
  const cPipe = accentColor || "#38BDF8";
  const chartData = data.map((d) => ({
    ...d,
    shortName: d.name.length > 16 ? `${d.name.slice(0, 15)}…` : d.name,
  }));

  return (
    <div style={{ width: "100%", height: "220px" }}>
      <ResponsiveContainer width="100%" height="100%">
        <BarChart data={chartData} margin={{ top: 8, right: 8, left: -4, bottom: 0 }}>
          <CartesianGrid stroke="rgba(148, 163, 184, 0.1)" vertical={false} />
          <XAxis
            dataKey="shortName"
            tick={{ fill: "#94A3B8", fontSize: 11 }}
            axisLine={{ stroke: "rgba(148, 163, 184, 0.16)" }}
            tickLine={false}
          />
          <YAxis
            tickFormatter={(v) => `$${fmtCompact(Number(v))}`}
            tick={{ fill: "#94A3B8", fontSize: 11 }}
            axisLine={false}
            tickLine={false}
            width={52}
          />
          <Tooltip content={<SpendPipelineTooltip />} />
          <Legend wrapperStyle={{ fontSize: "11.5px" }} />
          <Bar dataKey="spend" name="Ad Spend" fill={cSpend} radius={[4, 4, 0, 0]} maxBarSize={28} />
          <Bar dataKey="pipeline" name="Attributed Pipeline" fill={cPipe} radius={[4, 4, 0, 0]} maxBarSize={28} />
        </BarChart>
      </ResponsiveContainer>
    </div>
  );
}

const roots = new WeakMap<HTMLElement, Root>();

function getOrCreateRoot(el: HTMLElement): Root {
  let root = roots.get(el);
  if (!root) {
    root = createRoot(el);
    roots.set(el, root);
  }
  return root;
}

export const FreakinCharts = {
  renderTimeSeries(el: HTMLElement | null, props: TimeSeriesChartProps): void {
    if (!el) return;
    getOrCreateRoot(el).render(<ClientTimeSeriesChart {...props} />);
  },
  renderSpendPipeline(el: HTMLElement | null, props: SpendPipelineChartProps): void {
    if (!el) return;
    getOrCreateRoot(el).render(<SpendPipelineBarChart {...props} />);
  },
  unmount(el: HTMLElement | null): void {
    if (!el) return;
    const root = roots.get(el);
    if (root) {
      root.unmount();
      roots.delete(el);
    }
  },
};

declare global {
  interface Window {
    FreakinCharts?: typeof FreakinCharts;
  }
}

window.FreakinCharts = FreakinCharts;
