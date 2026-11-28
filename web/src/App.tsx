import { useEffect, useMemo, useState } from "react";
import { loadCatalog, type Catalog } from "./api";
import { groupStages, type Entry } from "./entries";
import { applyFilters, emptyFilters, entryFavorite, entryOwned, modesOf, type Filters } from "./filter";
import type { Ownership } from "./ownership";
import { contactEmail } from "./config";
import { useStored } from "./storage";
import { GraphicCard } from "./components/GraphicCard";
import { DetailDialog } from "./components/DetailDialog";
import { OwnershipDialog } from "./components/OwnershipDialog";

type Theme = "light" | "dark";

function systemTheme(): Theme {
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

export function App() {
  const [catalog, setCatalog] = useState<Catalog | null>(null);
  const [error, setError] = useState("");
  const [filters, setFilters] = useState<Filters>(emptyFilters);
  const [showDamaged, setShowDamaged] = useStored("kcs.showDamaged", false);
  const [favoriteIds, setFavoriteIds] = useStored<number[]>("kcs.favorites", []);
  const [ownership, setOwnership] = useStored<Ownership | null>("kcs.ownership", null);
  const [selected, setSelected] = useState<Entry | null>(null);
  const [ownOpen, setOwnOpen] = useState(false);
  const [theme, setTheme] = useStored<Theme>("kcs.theme", systemTheme());

  useEffect(() => {
    loadCatalog().then(setCatalog, (e: unknown) => setError(e instanceof Error ? e.message : String(e)));
  }, []);
  useEffect(() => {
    document.documentElement.dataset.theme = theme;
  }, [theme]);

  const entries = useMemo(() => (catalog ? groupStages(catalog.graphics) : []), [catalog]);
  const sections = useMemo(() => new Map((catalog?.sections ?? []).map((s) => [s.id, s])), [catalog]);
  const favorites = useMemo(() => new Set(favoriteIds), [favoriteIds]);
  const owned = useMemo(() => new Set(ownership?.shipIds ?? []), [ownership]);
  const years = useMemo(() => [...new Set((catalog?.graphics ?? []).map((g) => g.year))].sort((a, b) => b - a), [catalog]);
  const shipTypes = useMemo(() => {
    const m = new Map<number, string>();
    for (const s of catalog?.ships ?? []) m.set(s.ship_type_id, s.ship_type_name);
    return [...m].sort((a, b) => a[0] - b[0]);
  }, [catalog]);
  // Costume buttons count cards (stages of one costume count once).
  const costumeCounts = useMemo(() => {
    const m = new Map<string, number>();
    for (const e of entries) m.set(e.lead.costume, (m.get(e.lead.costume) ?? 0) + 1);
    return m;
  }, [entries]);
  const modes = useMemo(
    () => (filters.costume ? modesOf(entries, filters.costume) : []),
    [entries, filters.costume],
  );
  const selectCostume = (name: string) => setFilters((f) => ({ ...f, costume: name, mode: "" }));
  const result = useMemo(
    () => applyFilters(entries, sections, filters, owned, favorites),
    [entries, sections, filters, owned, favorites],
  );
  const shipEntries = useMemo(() => entries.filter((e) => e.lead.kind === "ship"), [entries]);
  const ownedCount = useMemo(() => shipEntries.filter((e) => entryOwned(e, owned)).length, [shipEntries, owned]);

  const set = <K extends keyof Filters>(k: K, v: Filters[K]) => setFilters((f) => ({ ...f, [k]: v }));
  // A favorite is kept by the first stage's graphic ID; any stage counts.
  const toggleFavorite = (e: Entry) => {
    const ids = new Set(e.stages.map((s) => s.id));
    setFavoriteIds(entryFavorite(e, favorites) ? favoriteIds.filter((x) => !ids.has(x)) : [...favoriteIds, e.lead.id]);
  };
  const related = (e: Entry) =>
    e.lead.ship ? entries.filter((o) => o.key !== e.key && o.lead.ship?.base_id === e.lead.ship!.base_id) : [];
  const filtered = JSON.stringify(filters) !== JSON.stringify(emptyFilters);

  return (
    <>
      <header className="site-header">
        <div className="wrap header-row">
          <h1>艦これ季節倉庫</h1>
          <p className="tagline">期間限定グラフィックを衣装・年・艦娘で探す</p>
          <button
            type="button"
            className="theme-toggle"
            role="switch"
            aria-checked={theme === "dark"}
            aria-label="ダークモード"
            onClick={() => setTheme(theme === "dark" ? "light" : "dark")}
          >
            <span className="theme-track" aria-hidden="true">
              <span className="theme-thumb">{theme === "dark" ? "☾" : "☀"}</span>
            </span>
            <span className="theme-label">{theme === "dark" ? "ダーク" : "ライト"}</span>
          </button>
          <button type="button" className="btn" onClick={() => setOwnOpen(true)}>
            {ownership ? `所持 ${ownedCount} / ${shipEntries.length}` : "所持を取り込む"}
          </button>
        </div>
      </header>

      <main className="wrap">
        <section className="filters" aria-label="絞り込み">
          <div className="chips" role="group" aria-label="衣装">
            <button type="button" aria-pressed={filters.costume === ""} onClick={() => selectCostume("")}>
              すべて
            </button>
            {(catalog?.costumes ?? []).map((c) => (
              <button key={c.name} type="button" aria-pressed={filters.costume === c.name} onClick={() => selectCostume(c.name)}>
                {c.name}
                <span className="chip-count">{costumeCounts.get(c.name) ?? 0}</span>
              </button>
            ))}
          </div>
          {modes.length > 1 && (
            <div className="chips chips-sub" role="group" aria-label="mode">
              <button type="button" aria-pressed={filters.mode === ""} onClick={() => set("mode", "")}>
                すべてのmode
              </button>
              {modes.map(([m, n]) => (
                <button key={m} type="button" aria-pressed={filters.mode === m} onClick={() => set("mode", m)}>
                  {m}
                  <span className="chip-count">{n}</span>
                </button>
              ))}
            </div>
          )}
          <div className="fields">
            <label>
              <span>年</span>
              <select value={filters.year} onChange={(e) => set("year", Number(e.target.value))}>
                <option value={0}>すべて</option>
                {years.map((y) => (
                  <option key={y} value={y}>
                    {y}
                  </option>
                ))}
              </select>
            </label>
            <label>
              <span>艦種</span>
              <select value={filters.shipTypeId} onChange={(e) => set("shipTypeId", Number(e.target.value))}>
                <option value={0}>すべて</option>
                {shipTypes.map(([id, name]) => (
                  <option key={id} value={id}>
                    {name}
                  </option>
                ))}
              </select>
            </label>
            <label>
              <span>並び</span>
              <select value={filters.sort} onChange={(e) => set("sort", e.target.value as Filters["sort"])}>
                <option value="new">新しい順</option>
                <option value="old">古い順</option>
                <option value="card">図鑑順</option>
              </select>
            </label>
            <label className="grow">
              <span>艦名・mode</span>
              <input
                type="search"
                value={filters.query}
                onChange={(e) => set("query", e.target.value)}
                placeholder="例: 赤城、水着"
              />
            </label>
          </div>
          <div className="toggles">
            {ownership && (
              <div className="seg" role="group" aria-label="所持">
                {(
                  [
                    ["", "すべて"],
                    ["owned", "所持"],
                    ["missing", "未所持"],
                  ] as const
                ).map(([v, label]) => (
                  <button key={v} type="button" aria-pressed={filters.owned === v} onClick={() => set("owned", v)}>
                    {label}
                  </button>
                ))}
              </div>
            )}
            <label className="check">
              <input type="checkbox" checked={showDamaged} onChange={(e) => setShowDamaged(e.target.checked)} />
              中破を表示
            </label>
            <label className="check">
              <input type="checkbox" checked={filters.favoritesOnly} onChange={(e) => set("favoritesOnly", e.target.checked)} />
              お気に入りだけ（{favoriteIds.length}）
            </label>
            <label className="check">
              <input type="checkbox" checked={filters.kind === "npc"} onChange={(e) => set("kind", e.target.checked ? "npc" : "")} />
              NPCだけ
            </label>
            {filtered && (
              <button type="button" className="btn-ghost" onClick={() => setFilters(emptyFilters)}>
                条件をクリア
              </button>
            )}
          </div>
        </section>

        {error && (
          <p className="error" role="alert">
            読み込めませんでした: {error}
          </p>
        )}
        {!catalog && !error && <p className="status">読み込み中…</p>}
        {catalog && (
          <>
            <p className="status" aria-live="polite">
              {result.length} 件
            </p>
            {result.length === 0 ? (
              <p className="empty">条件に合う季節グラはありません。</p>
            ) : (
              <div className="grid">
                {result.map((e) => (
                  <GraphicCard
                    key={e.key}
                    entry={e}
                    section={sections.get(e.lead.section_id)}
                    showDamaged={showDamaged}
                    owned={entryOwned(e, owned)}
                    favorite={entryFavorite(e, favorites)}
                    onOpen={() => setSelected(e)}
                    onToggleFavorite={() => toggleFavorite(e)}
                  />
                ))}
              </div>
            )}
          </>
        )}
      </main>

      <footer className="site-footer">
        <div className="wrap">
          <p>
            非公式のファンサイトです。『艦隊これくしょん -艦これ-』の画像の著作権は権利者に帰属します。
          </p>
          <p>
            季節グラの一覧: <a href="https://en.kancollewiki.net/Seasonal">English KanColle Wiki</a>（CC BY-NC-SA 4.0）／分類: <a href="https://wikiwiki.jp/kancolle/">艦隊これくしょん -艦これ- 攻略 Wiki</a>
          </p>
          {contactEmail && (
            <p>
              お問い合わせ: <a href={`mailto:${contactEmail}`}>{contactEmail}</a>
            </p>
          )}
        </div>
      </footer>

      {selected && (
        <DetailDialog
          key={selected.key}
          entry={selected}
          section={sections.get(selected.lead.section_id)}
          related={related(selected)}
          sections={sections}
          owned={owned}
          favorite={entryFavorite(selected, favorites)}
          onToggleFavorite={() => toggleFavorite(selected)}
          onSelect={setSelected}
          onClose={() => setSelected(null)}
        />
      )}
      {ownOpen && <OwnershipDialog current={ownership} onSave={setOwnership} onClose={() => setOwnOpen(false)} />}
    </>
  );
}
