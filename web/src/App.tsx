import React, { useCallback, useEffect, useState } from 'react';
import {
  Compass,
  Cpu,
  Flame,
  Hammer,
  Radio,
  Rocket,
  Shield,
  Sparkles,
  Store,
  Trophy,
  Zap,
} from 'lucide-react';
import { apiGet, apiPost } from './api';

type Tab = 'radar' | 'fleet' | 'forge' | 'market' | 'seasons';

interface Overview {
  user_id: number;
  username: string;
  faction: string;
  encampment: {
    id: string;
    name: string;
    level: number;
    x: number;
    y: number;
    region: string;
  };
  storage_cap: number;
  resources: Record<string, number>;
  weather: string;
  unread_notifications: number;
  demo: boolean;
}

interface MapNode {
  id: string;
  name: string;
  kind: string;
  x: number;
  y: number;
  level: number;
  region: string;
}

interface Anomaly {
  key: string;
  title: string;
  icon: string;
  danger: number;
  description: string;
  effect: string;
}

interface WorldMap {
  player: { x: number; y: number; radar_range: number; region: string };
  nodes: MapNode[];
  anomalies: Anomaly[];
  active_raids: {
    id: string;
    from_x: number;
    from_y: number;
    to_x: number;
    to_y: number;
    state: string;
    target_name: string;
  }[];
}

interface UnitItem {
  Key: string;
  Emoji: string;
  Title: string;
  Role: string;
  AttackRating: number;
  Cost: Record<string, number>;
  Flavor: string;
  owned: number;
}

interface ProceduralItem {
  id: string;
  name: string;
  slot: string;
  icon: string;
  rarity: string;
  modifiers: Record<string, number>;
}

interface SeasonData {
  season: {
    season_number: number;
    title: string;
    description: string;
    modifiers: Record<string, number>;
    ends_at: string;
  };
  leaderboard: {
    rank: number;
    user_id: number;
    username: string;
    points: number;
    raids_won: number;
    bosses_damaged: number;
  }[];
}

const RARITY_STYLES: Record<string, string> = {
  common: 'border-slate-600 bg-slate-900/80 text-slate-200',
  rare: 'border-sky-500/60 bg-sky-950/40 text-sky-300',
  epic: 'border-purple-500/60 bg-purple-950/40 text-purple-300',
  legendary: 'border-amber-500/70 bg-amber-950/40 text-amber-300',
  mythic: 'border-rose-500/80 bg-rose-950/50 text-rose-300',
};

export default function App() {
  const [tab, setTab] = useState<Tab>('radar');
  const [overview, setOverview] = useState<Overview | null>(null);
  const [worldMap, setWorldMap] = useState<WorldMap | null>(null);
  const [roster, setRoster] = useState<UnitItem[]>([]);
  const [seasonData, setSeasonData] = useState<SeasonData | null>(null);
  const [listings, setListings] = useState<{ id: string; seller: string; resource: string; amount: number; price_dollars: number }[]>([]);
  const [reports, setReports] = useState<{ id: string; title: string; loot?: string; timestamp: string }[]>([]);
  const [selectedNode, setSelectedNode] = useState<MapNode | null>(null);
  const [rolledItem, setRolledItem] = useState<ProceduralItem | null>(null);
  const [comboCount, setComboCount] = useState<number>(960);
  const [trainStep, setTrainStep] = useState<number>(10);
  const [sseConnected, setSseConnected] = useState(false);
  const [lastTickAt, setLastTickAt] = useState<string>('Live');
  const [toast, setToast] = useState<string | null>(null);

  const showToast = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(null), 3200);
  };

  const refreshAll = useCallback(async () => {
    try {
      const [ov, wm, fl, se, mk, rp, cat] = await Promise.all([
        apiGet<Overview>('/api/v1/player/overview'),
        apiGet<WorldMap>('/api/v1/world/map'),
        apiGet<{ roster: UnitItem[] }>('/api/v1/fleet/roster'),
        apiGet<SeasonData>('/api/v1/seasons/current'),
        apiGet<{ listings: { id: string; seller: string; resource: string; amount: number; price_dollars: number }[] }>('/api/v1/market/listings'),
        apiGet<{ reports: { id: string; title: string; loot?: string; timestamp: string }[] }>('/api/v1/combat/reports'),
        apiGet<{ procedural_gear_count: number }>('/api/v1/content/catalog'),
      ]);
      setOverview(ov);
      setWorldMap(wm);
      setRoster(fl.roster || []);
      setSeasonData(se);
      setListings(mk.listings || []);
      setReports(rp.reports || []);
      if (cat.procedural_gear_count) setComboCount(cat.procedural_gear_count);
    } catch (err) {
      console.error(err);
    }
  }, []);

  useEffect(() => {
    refreshAll();
    const es = new EventSource('/api/v1/events');
    es.addEventListener('connected', () => setSseConnected(true));
    es.addEventListener('tick', () => {
      setLastTickAt(new Date().toLocaleTimeString());
      refreshAll();
    });
    es.addEventListener('fleet_trained', () => refreshAll());
    es.onerror = () => setSseConnected(false);
    return () => es.close();
  }, [refreshAll]);

  const handleTrain = async (unitKey: string) => {
    try {
      const res = await apiPost<{ unit: string; quantity: number }>('/api/v1/fleet/train', {
        unit_key: unitKey,
        quantity: trainStep,
      });
      showToast(`Trained ${res.quantity}x ${res.unit}`);
      refreshAll();
    } catch (err: unknown) {
      showToast(err instanceof Error ? err.message : 'Training failed');
    }
  };

  const handleRollGear = async () => {
    try {
      const item = await apiPost<ProceduralItem>(`/api/v1/content/roll-gear?seed=${Date.now()}`);
      setRolledItem(item);
    } catch {
      showToast('Failed to forge gear');
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 pb-24">
      <header className="sticky top-0 z-30 border-b border-emerald-500/20 bg-slate-950/90 backdrop-blur-md">
        <div className="mx-auto max-w-5xl px-4 py-3 flex items-center justify-between gap-3">
          <div className="flex items-center gap-3">
            <div className="h-9 w-9 rounded-lg bg-emerald-500/15 border border-emerald-400/40 flex items-center justify-center text-emerald-400">
              <Radio className="h-5 w-5" />
            </div>
            <div>
              <div className="flex items-center gap-2">
                <h1 className="font-bold tracking-wide text-sm sm:text-base text-slate-50">
                  THE VAGABOND
                </h1>
                {overview?.demo && (
                  <span className="rounded bg-amber-500/20 border border-amber-500/40 px-1.5 py-0.5 text-[10px] font-semibold text-amber-300">
                    DEMO
                  </span>
                )}
              </div>
              <p className="text-xs text-slate-400">
                {overview ? `${overview.encampment.name} (Lv.${overview.encampment.level}) · [${overview.encampment.x}, ${overview.encampment.y}]` : 'Connecting to sector...'}
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2 text-xs">
            <span className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 border ${sseConnected ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-300' : 'border-slate-700 bg-slate-900 text-slate-400'}`}>
              <span className={`h-2 w-2 rounded-full ${sseConnected ? 'bg-emerald-400 animate-pulse' : 'bg-slate-500'}`} />
              {sseConnected ? `Tick: ${lastTickAt}` : 'Offline'}
            </span>
          </div>
        </div>

        {overview && (
          <div className="mx-auto max-w-5xl px-4 pb-2.5 grid grid-cols-3 sm:grid-cols-6 gap-2 text-xs">
            {[
              ['Scrap', overview.resources.scrap, '🔩', 'text-slate-300'],
              ['Metal', overview.resources.metal, '⚙️', 'text-sky-300'],
              ['Crystal', overview.resources.crystal, '💎', 'text-purple-300'],
              ['Rations', overview.resources.rations, '🥫', 'text-amber-300'],
              ['Power', overview.resources.electricity, '⚡', 'text-yellow-300'],
              ['Credits', overview.resources.dollars, '💵', 'text-emerald-300'],
            ].map(([label, val, icon, color]) => (
              <div key={String(label)} className="rounded-lg bg-slate-900/90 border border-slate-800 px-2.5 py-1.5 flex items-center justify-between">
                <span className="text-slate-400">{icon} {label}</span>
                <span className={`font-mono font-semibold ${color}`}>
                  {Math.floor(Number(val || 0)).toLocaleString()}
                </span>
              </div>
            ))}
          </div>
        )}
      </header>

      {toast && (
        <div className="fixed top-20 right-4 z-50 rounded-lg border border-emerald-400/50 bg-slate-900/95 px-4 py-2.5 text-sm text-emerald-300 shadow-lg">
          {toast}
        </div>
      )}

      <main className="mx-auto max-w-5xl px-4 pt-5 space-y-5">
        {overview && (
          <div className="rounded-xl border border-amber-500/30 bg-gradient-to-r from-amber-950/40 via-slate-900 to-slate-900 px-4 py-2.5 flex flex-wrap items-center justify-between gap-2 text-xs">
            <div className="flex items-center gap-2 text-amber-200">
              <Zap className="h-4 w-4 text-amber-400" />
              <span>Active Weather: <strong>{overview.weather}</strong></span>
            </div>
            <div className="text-slate-400">
              Storage Cap: <strong className="text-slate-200">{overview.storage_cap.toLocaleString()}</strong> · Faction: <strong className="text-emerald-300">{overview.faction}</strong>
            </div>
          </div>
        )}

        {tab === 'radar' && worldMap && (
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
            <div className="lg:col-span-2 rounded-2xl border border-emerald-500/25 bg-slate-900/70 p-4 radar-grid relative overflow-hidden">
              <div className="flex items-center justify-between mb-3">
                <h2 className="text-sm font-semibold uppercase tracking-wider text-emerald-300 flex items-center gap-2">
                  <Compass className="h-4 w-4" /> Tactical Sector Radar ({worldMap.player.region})
                </h2>
                <span className="text-xs text-slate-400">Radar Range: {worldMap.player.radar_range}km</span>
              </div>

              <svg viewBox="-500 -500 1000 1000" className="w-full h-80 sm:h-96 rounded-xl bg-slate-950/80 border border-slate-800">
                <circle cx={worldMap.player.x} cy={-worldMap.player.y} r={worldMap.player.radar_range} fill="rgba(16,185,129,0.05)" stroke="rgba(16,185,129,0.3)" strokeDasharray="8 6" />
                <line x1="-500" y1="0" x2="500" y2="0" stroke="rgba(148,163,184,0.12)" />
                <line x1="0" y1="-500" x2="0" y2="500" stroke="rgba(148,163,184,0.12)" />

                {worldMap.active_raids.map((r) => (
                  <line
                    key={r.id}
                    x1={r.from_x}
                    y1={-r.from_y}
                    x2={r.to_x}
                    y2={-r.to_y}
                    stroke="#f59e0b"
                    strokeWidth="3"
                    strokeDasharray="10 6"
                  />
                ))}

                <g transform={`translate(${worldMap.player.x}, ${-worldMap.player.y})`}>
                  <circle r="16" fill="rgba(16,185,129,0.25)" />
                  <circle r="7" fill="#10b981" />
                  <text y="24" textAnchor="middle" fill="#6ee7b7" fontSize="20" fontWeight="bold">YOU</text>
                </g>

                {worldMap.nodes.map((n) => {
                  const color = n.kind === 'world_boss' ? '#f43f5e' : n.kind === 'rogue_nest' ? '#f59e0b' : '#38bdf8';
                  return (
                    <g
                      key={n.id}
                      transform={`translate(${n.x}, ${-n.y})`}
                      onClick={() => setSelectedNode(n)}
                      className="cursor-pointer"
                    >
                      <circle r="18" fill="transparent" />
                      <circle r="8" fill={color} stroke="#0f172a" strokeWidth="2" />
                      <text y="-14" textAnchor="middle" fill="#cbd5e1" fontSize="18">{n.name}</text>
                    </g>
                  );
                })}
              </svg>

              {selectedNode && (
                <div className="mt-3 rounded-xl border border-slate-700 bg-slate-950/90 p-3 flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <div className="text-sm font-semibold text-white">{selectedNode.name}</div>
                    <div className="text-xs text-slate-400">
                      Type: {selectedNode.kind} · Level {selectedNode.level} · [{selectedNode.x}, {selectedNode.y}]
                    </div>
                  </div>
                  <button
                    onClick={() => showToast(`Recon & Raid staging queued for ${selectedNode.name}`)}
                    className="rounded-lg bg-amber-500 hover:bg-amber-400 text-slate-950 font-semibold px-3 py-1.5 text-xs flex items-center gap-1.5"
                  >
                    <Rocket className="h-3.5 w-3.5" /> Stage Raid
                  </button>
                </div>
              )}
            </div>

            <div className="space-y-4">
              <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4">
                <h3 className="text-xs font-semibold uppercase tracking-wider text-purple-300 mb-3 flex items-center gap-2">
                  <Sparkles className="h-4 w-4" /> Sector Anomalies
                </h3>
                <div className="space-y-2.5">
                  {worldMap.anomalies.map((a) => (
                    <div key={a.key} className="rounded-xl border border-slate-800 bg-slate-950/70 p-2.5">
                      <div className="flex items-center justify-between text-xs font-semibold">
                        <span>{a.icon} {a.title}</span>
                        <span className="text-rose-400">Danger {a.danger}</span>
                      </div>
                      <p className="text-[11px] text-slate-400 mt-1">{a.description}</p>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>
        )}

        {tab === 'fleet' && (
          <div className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <h2 className="text-base font-bold flex items-center gap-2">
                <Shield className="h-5 w-5 text-sky-400" /> Heavy Workshop & Fleet Roster
              </h2>
              <div className="flex items-center gap-1.5 bg-slate-900 border border-slate-800 rounded-lg p-1 text-xs">
                {[1, 10, 100].map((step) => (
                  <button
                    key={step}
                    onClick={() => setTrainStep(step)}
                    className={`px-2.5 py-1 rounded-md font-semibold ${trainStep === step ? 'bg-sky-500 text-slate-950' : 'text-slate-400 hover:text-white'}`}
                  >
                    x{step}
                  </button>
                ))}
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
              {roster.map((u) => (
                <div key={u.Key} className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 flex flex-col justify-between gap-3">
                  <div>
                    <div className="flex items-center justify-between">
                      <span className="text-sm font-bold text-white">{u.Emoji} {u.Title}</span>
                      <span className="rounded bg-slate-800 px-2 py-0.5 text-[11px] font-mono text-sky-300">
                        Owned: {u.owned}
                      </span>
                    </div>
                    <div className="mt-1 flex items-center gap-2 text-[11px] text-slate-400">
                      <span className="uppercase tracking-wider text-amber-300">{u.Role}</span>
                      <span>·</span>
                      <span>ATK {u.AttackRating}</span>
                    </div>
                    <p className="mt-2 text-xs text-slate-400 line-clamp-2">{u.Flavor}</p>
                  </div>

                  <div className="pt-2 border-t border-slate-800 flex items-center justify-between gap-2">
                    <div className="text-[11px] text-slate-400">
                      {Object.entries(u.Cost).map(([k, v]) => `${v * trainStep} ${k}`).join(' · ')}
                    </div>
                    <button
                      onClick={() => handleTrain(u.Key)}
                      className="shrink-0 rounded-lg bg-sky-500 hover:bg-sky-400 text-slate-950 font-semibold px-3 py-1.5 text-xs"
                    >
                      Train x{trainStep}
                    </button>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {tab === 'forge' && (
          <div className="rounded-2xl border border-purple-500/30 bg-slate-900/70 p-6 space-y-5">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h2 className="text-lg font-bold flex items-center gap-2 text-purple-200">
                  <Hammer className="h-5 w-5 text-purple-400" /> Procedural Gear Forge
                </h2>
                <p className="text-xs text-slate-400 mt-1">
                  Data-driven affix engine generating <strong className="text-purple-300">{comboCount.toLocaleString()}+</strong> unique prefix × base × suffix equipment combinations.
                </p>
              </div>
              <button
                onClick={handleRollGear}
                className="rounded-xl bg-purple-500 hover:bg-purple-400 text-slate-950 font-bold px-4 py-2 text-sm flex items-center gap-2"
              >
                <Cpu className="h-4 w-4" /> Forge Prototype
              </button>
            </div>

            {rolledItem ? (
              <div className={`rounded-2xl border p-5 ${RARITY_STYLES[rolledItem.rarity] || RARITY_STYLES.common}`}>
                <div className="flex items-center justify-between">
                  <div className="text-lg font-bold">{rolledItem.icon} {rolledItem.name}</div>
                  <span className="uppercase text-xs font-bold tracking-widest px-2.5 py-1 rounded-full bg-black/30">
                    {rolledItem.rarity} · {rolledItem.slot}
                  </span>
                </div>
                <div className="mt-4 grid grid-cols-2 sm:grid-cols-3 gap-2">
                  {Object.entries(rolledItem.modifiers).map(([stat, val]) => (
                    <div key={stat} className="rounded-lg bg-black/30 px-3 py-2 text-xs flex items-center justify-between">
                      <span className="text-slate-300">{stat}</span>
                      <span className="font-mono font-bold text-emerald-300">
                        {val < 1 ? `+${Math.round(val * 100)}%` : `+${val}`}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            ) : (
              <div className="rounded-xl border border-dashed border-slate-700 p-8 text-center text-sm text-slate-400">
                Click <strong>Forge Prototype</strong> to roll a procedural affixed module from the catalog.
              </div>
            )}
          </div>
        )}

        {tab === 'market' && (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 space-y-3">
              <h2 className="text-sm font-bold uppercase tracking-wider text-emerald-300 flex items-center gap-2">
                <Store className="h-4 w-4" /> Market Exchange
              </h2>
              {listings.map((l) => (
                <div key={l.id} className="rounded-xl border border-slate-800 bg-slate-950/70 p-3 flex items-center justify-between text-xs">
                  <div>
                    <div className="font-semibold text-white">{l.amount.toLocaleString()} {l.resource.toUpperCase()}</div>
                    <div className="text-slate-400">Seller: {l.seller}</div>
                  </div>
                  <div className="font-mono font-bold text-emerald-400">${l.price_dollars.toLocaleString()}</div>
                </div>
              ))}
            </div>

            <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-4 space-y-3">
              <h2 className="text-sm font-bold uppercase tracking-wider text-amber-300 flex items-center gap-2">
                <Flame className="h-4 w-4" /> Live Combat & Intel Feed
              </h2>
              {reports.map((r) => (
                <div key={r.id} className="rounded-xl border border-slate-800 bg-slate-950/70 p-3 text-xs space-y-1">
                  <div className="font-semibold text-slate-100">{r.title}</div>
                  {r.loot && <div className="text-emerald-300">{r.loot}</div>}
                </div>
              ))}
            </div>
          </div>
        )}

        {tab === 'seasons' && seasonData && (
          <div className="space-y-4">
            <div className="rounded-2xl border border-amber-500/40 bg-gradient-to-br from-amber-950/40 via-slate-900 to-slate-900 p-5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h2 className="text-lg font-bold text-amber-300 flex items-center gap-2">
                  <Trophy className="h-5 w-5" /> {seasonData.season.title}
                </h2>
                <span className="text-xs text-slate-300">
                  Ends {new Date(seasonData.season.ends_at).toLocaleDateString()}
                </span>
              </div>
              <p className="text-xs text-slate-300 mt-2">{seasonData.season.description}</p>
            </div>

            <div className="rounded-2xl border border-slate-800 bg-slate-900/70 overflow-hidden">
              <table className="w-full text-left text-xs">
                <thead className="bg-slate-900 text-slate-400 uppercase">
                  <tr>
                    <th className="px-4 py-3">Rank</th>
                    <th className="px-4 py-3">Commander</th>
                    <th className="px-4 py-3 text-right">Raids Won</th>
                    <th className="px-4 py-3 text-right">Season Pts</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800">
                  {seasonData.leaderboard.map((row) => (
                    <tr key={row.user_id} className="hover:bg-slate-800/40">
                      <td className="px-4 py-3 font-mono font-bold text-amber-300">#{row.rank}</td>
                      <td className="px-4 py-3 font-semibold text-white">{row.username}</td>
                      <td className="px-4 py-3 text-right text-slate-300">{row.raids_won}</td>
                      <td className="px-4 py-3 text-right font-mono font-bold text-emerald-400">
                        {row.points.toLocaleString()}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </main>

      <nav className="fixed bottom-0 inset-x-0 z-30 border-t border-slate-800 bg-slate-950/95 backdrop-blur-md">
        <div className="mx-auto max-w-5xl grid grid-cols-5 text-[11px]">
          {[
            { id: 'radar', label: 'Radar', icon: Compass },
            { id: 'fleet', label: 'Hangar', icon: Shield },
            { id: 'forge', label: 'Forge', icon: Hammer },
            { id: 'market', label: 'Market', icon: Store },
            { id: 'seasons', label: 'Seasons', icon: Trophy },
          ].map(({ id, label, icon: Icon }) => (
            <button
              key={id}
              onClick={() => setTab(id as Tab)}
              className={`py-2.5 flex flex-col items-center gap-1 transition ${
                tab === id ? 'text-emerald-400 font-semibold' : 'text-slate-400 hover:text-slate-200'
              }`}
            >
              <Icon className="h-4 w-4" />
              <span>{label}</span>
            </button>
          ))}
        </div>
      </nav>
    </div>
  );
}
