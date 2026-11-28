import { useEffect, useRef, useState } from "react";
import { parseOwnership, type Ownership } from "../ownership";

interface Props {
  current: Ownership | null;
  onSave: (o: Ownership | null) => void;
  onClose: () => void;
}

export function OwnershipDialog({ current, onSave, onClose }: Props) {
  const ref = useRef<HTMLDialogElement>(null);
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  useEffect(() => {
    const d = ref.current;
    if (d && !d.open) d.showModal();
  }, []);

  const save = () => {
    try {
      onSave(parseOwnership(text));
      ref.current?.close();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <dialog ref={ref} className="own" onClose={onClose} aria-labelledby="own-title">
      <h2 id="own-title">所持艦娘の取り込み</h2>
      <p>
        制空権シミュレータなどで書き出した<strong>艦隊分析コード</strong>、またはゲームの <code>port</code> の応答を貼り付けてください。
        データはこのブラウザの中だけに保存し、サーバーには送りません。
      </p>
      {current && (
        <p className="own-current">
          取り込み済み: {current.count}隻（{current.shipIds.length}種）・{new Date(current.importedAt).toLocaleString("ja-JP")}
        </p>
      )}
      <textarea
        value={text}
        onChange={(e) => {
          setText(e.target.value);
          setError("");
        }}
        rows={8}
        placeholder='[{"id":1,"ship_id":83,"lv":99}, ...]'
        aria-label="艦隊分析コード"
        aria-invalid={error !== ""}
        aria-describedby={error ? "own-error" : undefined}
      />
      {error && (
        <p id="own-error" className="error" role="alert">
          {error}
        </p>
      )}
      <div className="own-actions">
        {current && (
          <button
            type="button"
            className="btn-ghost"
            onClick={() => {
              onSave(null);
              ref.current?.close();
            }}
          >
            所持データを消す
          </button>
        )}
        <button type="button" className="btn-ghost" onClick={() => ref.current?.close()}>
          やめる
        </button>
        <button type="button" className="btn" onClick={save} disabled={text.trim() === ""}>
          取り込む
        </button>
      </div>
    </dialog>
  );
}
