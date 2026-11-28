import type { Entry } from "../entries";
import { stagesLabel } from "../entries";
import type { Section } from "../types";

interface Props {
  entry: Entry;
  section?: Section;
  showDamaged: boolean;
  owned: boolean;
  favorite: boolean;
  onOpen: () => void;
  onToggleFavorite: () => void;
}

export function GraphicCard({ entry, section, showDamaged, owned, favorite, onOpen, onToggleFavorite }: Props) {
  const g = entry.lead;
  const damaged = showDamaged && g.damaged?.thumb;
  const img = damaged ? g.damaged!.thumb! : (g.normal.thumb ?? g.normal.full);
  const name = stagesLabel(entry);
  return (
    <article className="card">
      <button type="button" className="card-open" onClick={onOpen} aria-label={`${name} ${g.year} ${g.mode_ja ?? ""} の詳細`}>
        <div className="card-img">
          {img ? (
            <img src={img.url} width={img.width} height={img.height} alt="" loading="lazy" decoding="async" />
          ) : (
            <span className="noimg">画像なし</span>
          )}
          {showDamaged && !g.damaged && <span className="tag tag-muted">中破なし</span>}
          {entry.stages.length > 1 && <span className="tag tag-stages">{entry.stages.length}段階</span>}
        </div>
        <div className="card-body">
          <p className="card-name">
            <span className="card-name-text">{name}</span>
            {g.kind === "npc" && <span className="tag tag-muted">NPC</span>}
          </p>
          <p className="card-mode">{g.mode_ja ?? "\u00a0"}</p>
          <p className="card-meta">
            {g.year}・{section?.name_ja}
          </p>
        </div>
      </button>
      {owned && <span className="tag tag-owned card-owned">所持</span>}
      <button
        type="button"
        className={`fav${favorite ? " fav-on" : ""}`}
        aria-pressed={favorite}
        aria-label={favorite ? "お気に入りから外す" : "お気に入りに追加"}
        onClick={onToggleFavorite}
      >
        {favorite ? "★" : "☆"}
      </button>
    </article>
  );
}
