import { useEffect, useRef, useState } from "react";
import type { Entry } from "../entries";
import { stagesLabel } from "../entries";
import { isOwned, nameOf } from "../filter";
import type { Section } from "../types";

interface Props {
  entry: Entry;
  section?: Section;
  related: Entry[];
  sections: Map<number, Section>;
  owned: Set<number>;
  favorite: boolean;
  onToggleFavorite: () => void;
  onSelect: (e: Entry) => void;
  onClose: () => void;
}

export function DetailDialog({ entry, section, related, sections, owned, favorite, onToggleFavorite, onSelect, onClose }: Props) {
  const ref = useRef<HTMLDialogElement>(null);
  const [stage, setStage] = useState(0);
  const [damaged, setDamaged] = useState(false);
  useEffect(() => {
    const d = ref.current;
    if (d && !d.open) d.showModal();
  }, []);

  const g = entry.stages[stage] ?? entry.lead;
  const img = damaged && g.damaged?.full ? g.damaged.full : g.normal.full;
  const ownedStages = entry.stages.filter((s) => isOwned(s, owned));
  return (
    <dialog
      ref={ref}
      className="detail"
      onClose={onClose}
      onClick={(e) => {
        if (e.target === ref.current) ref.current?.close(); // click on the backdrop
      }}
      aria-labelledby="detail-title"
    >
      <div className="detail-inner">
        <div className="detail-img">
          {img ? <img src={img.url} width={img.width} height={img.height} alt={`${nameOf(g)}（${damaged ? "中破" : "通常"}）`} /> : <span className="noimg">画像なし</span>}
        </div>
        <div className="detail-info">
          <button type="button" className="close" onClick={() => ref.current?.close()} aria-label="閉じる">
            ×
          </button>
          <h2 id="detail-title">{stagesLabel(entry)}</h2>
          <p className="detail-mode">{entry.lead.mode_ja ?? "（mode名なし）"}</p>
          {entry.stages.length > 1 && (
            <div className="seg seg-wrap" role="group" aria-label="改造段階">
              {entry.stages.map((s, i) => (
                <button key={s.id} type="button" aria-pressed={i === stage} onClick={() => setStage(i)}>
                  {nameOf(s)}
                </button>
              ))}
            </div>
          )}
          <dl className="detail-list">
            <dt>年</dt>
            <dd>{g.year}</dd>
            <dt>時期</dt>
            <dd>{section?.name_ja}</dd>
            {g.ship && (
              <>
                <dt>艦種</dt>
                <dd>{g.ship.ship_type_name}</dd>
              </>
            )}
            <dt>所持</dt>
            <dd>{g.kind === "npc" ? "—" : ownedStages.length > 0 ? ownedStages.map(nameOf).join("、") : "未所持"}</dd>
          </dl>
          <div className="seg" role="group" aria-label="表示する絵">
            <button type="button" aria-pressed={!damaged} onClick={() => setDamaged(false)}>
              通常
            </button>
            <button type="button" aria-pressed={damaged} disabled={!g.damaged?.full} onClick={() => setDamaged(true)}>
              中破{g.damaged?.full ? "" : "（なし）"}
            </button>
          </div>
          <button type="button" className={`fav-wide${favorite ? " fav-on" : ""}`} aria-pressed={favorite} onClick={onToggleFavorite}>
            {favorite ? "★ お気に入り" : "☆ お気に入りに追加"}
          </button>
          {related.length > 0 && (
            <section className="related" aria-label="同じ艦のほかの季節グラ">
              <h3>同じ艦の季節グラ（{related.length}）</h3>
              <ul>
                {related.map((r) => {
                  const t = r.lead.normal.thumb ?? r.lead.normal.full;
                  return (
                    <li key={r.key}>
                      <button type="button" onClick={() => onSelect(r)} title={`${stagesLabel(r)} ${r.lead.year} ${r.lead.mode_ja ?? ""}`}>
                        {t && <img src={t.url} width={t.width} height={t.height} alt="" loading="lazy" />}
                        <span>
                          {r.lead.year}
                          <br />
                          {r.lead.mode_ja ?? sections.get(r.lead.section_id)?.name_ja}
                        </span>
                      </button>
                    </li>
                  );
                })}
              </ul>
            </section>
          )}
        </div>
      </div>
    </dialog>
  );
}
