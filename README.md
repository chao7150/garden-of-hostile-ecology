インターネット上の無差別な不正アクセスをハニーポットで誘引し、ときにダミーレスポンスで攻撃者の情報を収集し、そのアクセスログを集積し、可視化したり、アート化したりする

---

## garden-app — リアルタイム可視化

ハニーポットへの攻撃をリアルタイムで 20×20 グリッドに可視化する Web アプリ。  
攻撃が来た瞬間に対応するタイルが緑色に発光し、熱拡散モデルで周囲に広がりながら約 20 秒かけて消える。

### 構成

| ディレクトリ | 役割 |
|---|---|
| `garden-app/orchestrator/` | Node.js + Fastify + Socket.io バックエンド |
| `garden-app/viewer/` | React + Three.js フロントエンド |

### ローカル開発での起動方法

**バックエンド (Orchestrator) の起動:**
```bash
cd garden-app/orchestrator
npm install
npx ts-node index.ts
# http://localhost:3001 で起動
```

**フロントエンド (Viewer) の起動:**
```bash
cd garden-app/viewer
npm install
npm run dev
# http://localhost:5173 で起動
```

### 日付指定

URL パラメータ `date` で集計基準日を変更できます（ISO 8601 形式）。

```
http://localhost:5173/?date=2026-04-01
```

### 独立動作（ダミーデータ）

QuestDB やハニーポットがなくても単独で動作します。  
Orchestrator 起動時に 30 日分・5000 件のダミー攻撃イベントを自動生成し、5 秒ごとにランダムな攻撃イベントを Socket.io で配信します。

---



## データ運用

### JSONLログからQuestDBへのインポート
過去のJSONL形式のログをQuestDBへ手動でインポートするためのスクリプトが用意されています。

**実行方法（リモートサーバー上で完結させる場合）:**
```bash
# 過去12時間分のログをインポート
python3 scripts/import_to_questdb.py --hours 12
```

**引数:**
- `--file`: JSONLファイルのパス（デフォルト: `logs/var/log/honeypot/processed/events_db.jsonl`）
- `--hours`: 遡る時間数（デフォルト: `12`）
- `--url`: QuestDBのURL（デフォルト: `http://localhost:9000`）

---

## 開発・管理用コマンド

### QuestDB 管理画面へのアクセス
ローカルPCから本番環境の QuestDB 管理画面 (Web Console) にアクセスするには、SSHポートフォワーディングを使用します。

```bash
ssh -L 9000:localhost:9000 -p <SSH_PORT> root@garden -N
```
実行後、ブラウザで [http://localhost:9000](http://localhost:9000) を開いてください。
