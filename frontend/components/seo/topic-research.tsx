"use client";

import { useEffect, useState, type ReactNode } from "react";
import Link from "next/link";
import { ChevronDown, Download, HelpCircle, Loader2, Search, Star } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";
const FAV_KEY = "dmtool_topic_favorites";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };
type ViewId = "cards" | "explorer" | "overview" | "mindmap";
type Headline = { title: string; url: string; domain: string; position: number };
type Subtopic = {
  key: string;
  label: string;
  volume: number;
  avg_kd?: number | null;
  keyword_n: number;
  covered: boolean;
  headlines: Headline[];
  questions: string[];
  related: string[];
  keywords: string[];
  efficiency: Cell;
  facebook: Cell;
  backlinks: Cell;
};

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(0);
}

function CellView({ cell }: { cell?: Cell }) {
  if (!cell || cell.status === "empty") return <span className="text-slate-400">—</span>;
  if (cell.status === "not_implemented" || cell.status === "locked") {
    return <span className="text-[12px] text-slate-400">{cell.label || "Not implemented"}</span>;
  }
  if (cell.text) return <span>{cell.text}</span>;
  if (cell.value == null) return <span className="text-slate-400">—</span>;
  return <span className="tabular-nums">{fmtNum(cell.value)}</span>;
}

function readFavs(): { keyword: string; competitor: string }[] {
  try {
    const raw = localStorage.getItem(FAV_KEY);
    const parsed = raw ? JSON.parse(raw) : [];
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

const FAQS = [
  { q: "What is Topic Research?", a: "It turns a seed topic into leftover-word subtopics from DataForSEO Labs suggestions and related keywords, plus Google organic titles for that seed. It is not Keyword Magic Tool and not Search Console." },
  { q: "How are subtopics built?", a: "Groups are leftover words after removing the seed tokens. The first leftover word is the card. This is not Semrush’s topic index." },
  { q: "What are headlines?", a: "Organic titles from a depth-10 Google SERP for the seed (United States). They are not BuzzSumo most-shared headlines." },
  { q: "What does a green card mean?", a: "The leftover token appears in up to 15 Labs ranked keywords for the competitor domain you entered. Semrush uses a top-100 SERP; we do not." },
  { q: "Why is Topic efficiency Not implemented?", a: "Semrush topic efficiency is a KD + volume score. We sort by volume, then lower KD, and do not invent a composite." },
  { q: "Can I send cards to Trello?", a: "Send to Trello stays Not implemented." },
  { q: "Where are favorites stored?", a: "Favorites stay in this browser (localStorage) for v1. They do not sync across accounts yet." },
  { q: "How many searches do I get?", a: "Free and SEO get 2 lifetime searches. Pro+ and Advanced are unlimited. Free shows up to 10 Labs rows; paid shows 50." },
  { q: "Can I export?", a: "Export CSV is off on Free. SEO and above can download visible subtopics. Trello stays Not implemented." },
];

export function TopicResearchPanel({
  projectId,
  defaultDomain,
}: {
  projectId?: number;
  defaultDomain?: string;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [keyword, setKeyword] = useState("");
  const [competitor, setCompetitor] = useState("");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [view, setView] = useState<ViewId>("cards");
  const [openFaq, setOpenFaq] = useState<number | null>(0);
  const [favs, setFavs] = useState<{ keyword: string; competitor: string }[]>([]);

  useEffect(() => { setFavs(readFavs()); }, []);

  const load = async () => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getTopicResearch(projectId, keyword.trim(), { competitor: competitor.trim() || undefined });
      setData(res.data?.data ?? res.data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [projectId]);

  const runSearch = async () => {
    if (!projectId) return;
    setSearching(true);
    try {
      const res = await dashboardApi.getTopicResearch(projectId, keyword.trim(), { competitor: competitor.trim() || undefined, fetch: true });
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Search failed.");
    } finally {
      setSearching(false);
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const honesty = reports.honesty || data?.message || "";
  const subtopics: Subtopic[] = reports.subtopics ?? [];
  const headlines: Headline[] = reports.headlines ?? [];
  const questions: string[] = reports.questions ?? [];
  const related: string[] = reports.related_searches ?? [];

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    if (!subtopics.length) {
      toast("No subtopics to export yet.");
      return;
    }
    const header = "subtopic,volume,avg_kd,keywords,covered";
    const lines = subtopics.map((s) =>
      [s.label, s.volume, s.avg_kd ?? "", (s.keywords || []).join("|"), s.covered ? "yes" : ""]
        .map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`)
        .join(",")
    );
    const blob = new Blob([[header, ...lines].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `topic-research-${data?.keyword || "export"}.csv`;
    a.click();
  };

  const toggleFav = () => {
    const kw = (data?.keyword || keyword).trim();
    if (!kw) return;
    const next = favs.some((f) => f.keyword === kw && f.competitor === (competitor || ""))
      ? favs.filter((f) => !(f.keyword === kw && f.competitor === (competitor || "")))
      : [...favs, { keyword: kw, competitor: competitor || "" }];
    setFavs(next);
    try { localStorage.setItem(FAV_KEY, JSON.stringify(next)); } catch {}
  };

  const isFav = favs.some((f) => f.keyword === (data?.keyword || keyword) && f.competitor === (competitor || ""));

  if (loading) {
    return (
      <div className="min-h-[calc(100vh-4rem)] flex items-center justify-center" style={{ background: PAGE_BG }}>
        <Loader2 className="w-8 h-8 animate-spin text-slate-300" />
      </div>
    );
  }

  return (
    <div className="min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="sticky top-0 z-20 bg-white border-b border-slate-200">
        <form
          className="flex flex-wrap items-center gap-2 px-4 py-2.5 border-b border-slate-100"
          onSubmit={(e) => { e.preventDefault(); runSearch(); }}
        >
          <div className="relative flex-1 min-w-[220px] max-w-xl">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400" />
            <input
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              placeholder="Enter a topic"
              className="w-full h-9 pl-8 pr-3 text-[13px] border border-slate-200 bg-white rounded-sm"
            />
          </div>
          <select disabled className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm">
            <option>United States</option>
          </select>
          <input
            value={competitor}
            onChange={(e) => setCompetitor(e.target.value)}
            placeholder="Competitor domain (optional)"
            className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm w-52"
          />
          <button
            type="submit"
            disabled={searching || !projectId}
            className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm"
            style={{ background: ORANGE }}
          >
            {searching ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
            Search
          </button>
        </form>

        <div className="px-4 pt-3 pb-2">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}
            <span className="text-slate-600">Content Ideas</span>
            {" › "}
            <span className="text-slate-600">Topic Research</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Topic Research{data?.keyword ? `: ${data.keyword}` : ""}
            </h1>
            {limits.plan_label ? (
              <span className="h-5 px-1.5 inline-flex items-center text-[10px] font-semibold uppercase tracking-wide bg-slate-100 text-slate-600">
                {limits.plan_label}
              </span>
            ) : null}
            <span className="text-[11px] text-slate-400">
              {limits.unlimited ? "Unlimited searches" : `${data?.used_lifetime ?? 0}/${limits.searches_lifetime ?? 2} lifetime`}
            </span>
            <button type="button" onClick={toggleFav} className="inline-flex h-8 items-center gap-1 px-2 text-[12px] text-slate-600 border border-slate-200 bg-white rounded-sm">
              <Star className={`w-3.5 h-3.5 ${isFav ? "fill-amber-400 text-amber-400" : ""}`} /> Favorite
            </button>
            <button
              type="button"
              onClick={exportCSV}
              disabled={!limits.export_csv}
              className="ml-auto inline-flex h-8 items-center gap-1.5 px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white hover:bg-slate-50 disabled:opacity-50 rounded-sm"
            >
              <Download className="w-3.5 h-3.5" /> Export
            </button>
          </div>
          <div className="mt-2 flex flex-wrap items-center gap-3 text-[12px] text-slate-600">
            <span className="inline-flex items-center gap-1.5 border-b-2 px-1" style={{ borderColor: ORANGE }}>🇺🇸 US</span>
            <span className="text-slate-400" title="This lookup is Google United States only.">🇬🇧 UK</span>
            <span>Desktop · English</span>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-5 px-4 text-[13px] border-t border-slate-100">
          {([
            { id: "cards", label: "Cards" },
            { id: "explorer", label: "Explorer" },
            { id: "overview", label: "Overview" },
            { id: "mindmap", label: "Mind Map" },
          ] as const).map((t) => (
            <button
              key={t.id}
              type="button"
              onClick={() => setView(t.id)}
              className={`h-10 inline-flex items-center border-b-2 ${view === t.id ? "border-[#ff642d] text-slate-900 font-medium" : "border-transparent text-slate-500"}`}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>

      <div className="px-4 py-4 space-y-4">
        {data?.configured === false ? <p className="text-[13px] text-slate-600">{data.message}</p> : null}

        <div className="grid grid-cols-2 md:grid-cols-4 bg-white border border-slate-200">
          {[
            { label: "Subtopics", value: fmtNum(subtopics.length) },
            { label: "Volume", value: reports.total_volume ? fmtNum(reports.total_volume) : "—" },
            { label: "Topic efficiency", cell: reports.topic_efficiency as Cell | undefined },
            { label: "Facebook", cell: reports.facebook as Cell | undefined },
          ].map((m, i) => (
            <div key={m.label} className={`px-3 py-3 min-h-[72px] ${i ? "border-l border-slate-200" : ""}`}>
              <p className="text-[11px] text-slate-500">{m.label}</p>
              <p className="mt-0.5 text-[18px] font-semibold text-slate-900 leading-tight">
                {m.cell ? <CellView cell={m.cell} /> : m.value}
              </p>
            </div>
          ))}
        </div>

        {view === "cards" ? (
          <div className="grid md:grid-cols-2 xl:grid-cols-3 gap-3">
            {subtopics.length === 0 ? (
              <p className="text-[13px] text-slate-400 col-span-full">—</p>
            ) : subtopics.map((s) => (
              <div key={s.key} className={`bg-white border p-3 ${s.covered ? "border-emerald-400 bg-emerald-50/40" : "border-slate-200"}`}>
                <div className="flex items-start justify-between gap-2">
                  <h3 className="text-[14px] font-semibold text-slate-900 capitalize">{s.label}</h3>
                  <span className="text-[11px] tabular-nums text-slate-500">{fmtNum(s.volume)}</span>
                </div>
                <p className="text-[11px] text-slate-500 mt-1">KD {s.avg_kd != null ? s.avg_kd : "—"} · {s.keyword_n} keywords</p>
                <p className="text-[11px] text-slate-400 mt-1">Efficiency <CellView cell={s.efficiency} /></p>
                <ul className="mt-2 space-y-1">
                  {(s.headlines || []).slice(0, 3).map((h) => (
                    <li key={h.url} className="text-[12px] text-slate-700 truncate">{h.title || "—"}</li>
                  ))}
                </ul>
                <Link
                  href={`/seo/content-template?keyword=${encodeURIComponent(s.label)}`}
                  className="inline-block mt-2 text-[12px] font-medium"
                  style={{ color: ORANGE }}
                >
                  Create SEO Content Template
                </Link>
              </div>
            ))}
          </div>
        ) : null}

        {view === "explorer" ? (
          <div className="bg-white border border-slate-200 overflow-x-auto">
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-left text-[11px] uppercase tracking-wide text-slate-500 border-b border-slate-200">
                  <th className="px-3 py-2">Subtopic</th>
                  <th className="px-3 py-2">Volume</th>
                  <th className="px-3 py-2">KD</th>
                  <th className="px-3 py-2">Keywords</th>
                  <th className="px-3 py-2">Covered</th>
                  <th className="px-3 py-2">Efficiency</th>
                </tr>
              </thead>
              <tbody>
                {subtopics.length === 0 ? (
                  <tr><td className="px-3 py-4 text-slate-400" colSpan={6}>—</td></tr>
                ) : subtopics.map((s) => (
                  <tr key={s.key} className="border-t border-slate-100">
                    <td className="px-3 py-2 capitalize font-medium">{s.label}</td>
                    <td className="px-3 py-2 tabular-nums">{fmtNum(s.volume)}</td>
                    <td className="px-3 py-2 tabular-nums">{s.avg_kd != null ? s.avg_kd : "—"}</td>
                    <td className="px-3 py-2 tabular-nums">{s.keyword_n}</td>
                    <td className="px-3 py-2">{s.covered ? "Yes" : "—"}</td>
                    <td className="px-3 py-2"><CellView cell={s.efficiency} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : null}

        {view === "overview" ? (
          <div className="grid md:grid-cols-3 gap-4">
            <Box title="Headlines">
              {headlines.length === 0 ? <p className="text-[13px] text-slate-400">—</p> : headlines.map((h) => (
                <p key={h.url} className="text-[13px] text-slate-800 truncate">{h.title}</p>
              ))}
            </Box>
            <Box title="Questions">
              {questions.length === 0 ? <p className="text-[13px] text-slate-400">—</p> : questions.slice(0, 12).map((q) => (
                <p key={q} className="text-[13px] text-slate-800">{q}</p>
              ))}
            </Box>
            <Box title="Related searches">
              {related.length === 0 ? <p className="text-[13px] text-slate-400">—</p> : related.slice(0, 12).map((q) => (
                <p key={q} className="text-[13px] text-slate-800">{q}</p>
              ))}
            </Box>
          </div>
        ) : null}

        {view === "mindmap" ? (
          <div className="bg-white border border-slate-200 p-4">
            <h2 className="text-[15px] font-semibold text-slate-900">Mind Map</h2>
            <p className="text-[11px] text-slate-400 mt-0.5">Leftover-word groups indented under the seed. This is not a graph layout.</p>
            <p className="mt-3 text-[14px] font-medium text-slate-900">{data?.keyword || keyword || "—"}</p>
            <ul className="mt-2 ml-4 border-l border-slate-200 pl-3 space-y-1">
              {subtopics.length === 0 ? <li className="text-[13px] text-slate-400">—</li> : subtopics.map((s) => (
                <li key={s.key} className="text-[13px] capitalize text-slate-700">{s.label} · {fmtNum(s.volume)}</li>
              ))}
            </ul>
          </div>
        ) : null}

        <div className="grid md:grid-cols-3 gap-4">
          <Box title="Trello">
            <p className="text-[13px] text-slate-400">Not implemented</p>
            <p className="text-[11px] text-slate-400 mt-1">Send to Trello stays out of this replica.</p>
          </Box>
          <Box title="Favorites">
            {favs.length === 0 ? <p className="text-[13px] text-slate-400">—</p> : favs.map((f) => (
              <p key={f.keyword + f.competitor} className="text-[13px] text-slate-800">{f.keyword}</p>
            ))}
            <p className="text-[11px] text-slate-400 mt-1">Stored in this browser only.</p>
          </Box>
          <Box title="SEO Content Template">
            <Link href="/seo/content-template" className="text-[13px] font-medium" style={{ color: ORANGE }}>
              Open SEO Content Template
            </Link>
          </Box>
        </div>

        <FaqBlock items={FAQS} openFaq={openFaq} setOpenFaq={setOpenFaq} />
        <p className="text-[11px] text-slate-400 pb-8">{honesty}</p>
      </div>
    </div>
  );
}

function Box({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="bg-white border border-slate-200 p-4">
      <h3 className="text-[14px] font-semibold text-slate-800 mb-2">{title}</h3>
      {children}
    </div>
  );
}

export function FaqBlock({
  items,
  openFaq,
  setOpenFaq,
}: {
  items: { q: string; a: string }[];
  openFaq: number | null;
  setOpenFaq: (n: number | null) => void;
}) {
  return (
    <div className="bg-white border border-slate-200">
      <div className="px-4 py-3 border-b border-slate-100 flex items-center gap-2">
        <HelpCircle className="w-4 h-4 text-slate-400" />
        <h2 className="text-[15px] font-semibold text-slate-900">FAQ</h2>
      </div>
      <ul>
        {items.map((item, i) => (
          <li key={item.q} className="border-t border-slate-100">
            <button
              type="button"
              className="w-full flex items-center justify-between px-4 py-3 text-left text-[13px] font-medium text-slate-800"
              onClick={() => setOpenFaq(openFaq === i ? null : i)}
            >
              {item.q}
              <ChevronDown className={`w-4 h-4 text-slate-400 ${openFaq === i ? "rotate-180" : ""}`} />
            </button>
            {openFaq === i ? <p className="px-4 pb-3 text-[13px] text-slate-600">{item.a}</p> : null}
          </li>
        ))}
      </ul>
    </div>
  );
}

