# textro99-proto

textro99（99店バトルロイヤル型・たこ焼き経営タイピングゲーム）の **プロトコル定義＝全リポジトリの唯一の共有契約**。
server(Go) / web(TS) / unity(C#) は、このリポジトリの型を各言語で参照して同一の WebSocket エンドポイントに接続する。
※ 旧構想（寿司・直接攻撃型）の攻撃/相殺/コンボ/ダケン/KO 系は全廃（`v0.2.0` で全面刷新。用語集13章）。

- ルール・責務・禁止事項の正典 → [AGENTS.md](./AGENTS.md)
- メッセージ仕様（どのイベントがいつ飛ぶか）の正典 → `Textro99-Docs/02_共通仕様/02_プロトコル仕様.md`
- GameParameters スキーマの正典 → `Textro99-Docs/02_共通仕様/03_パラメータ仕様.md`

このリポジトリは**何にも依存しない**（純粋な契約）。判定の権威は常にサーバー側。

## リポジトリ構成

```
Textro99-Proto/
  go.mod                              Go モジュール（module github.com/Okashimachi/Textro99-Proto）
  proto/messages.go                   Go 型（package proto）★正典
  ts/types.ts                         TypeScript 型（手ミラー）
  ts/package.json                     npm パッケージ定義
  csharp/Textro99.Proto/Messages.cs   C# 型（手ミラー）
  csharp/Textro99.Proto/*.csproj      NuGet パッケージ定義
```

3言語は**手ミラー**で対を保つ。1つのメッセージを追加・変更したら3言語すべてを同じ変更で揃える（AGENTS §2）。

## 配布方式

| 言語 | 方式 | パッケージ識別子 | 参照 |
|---|---|---|---|
| Go | Go モジュール（git 直参照。レジストリ無し） | `github.com/Okashimachi/Textro99-Proto` | import path は `github.com/Okashimachi/Textro99-Proto/proto` |
| TS | npm（GitHub Packages） | `@okashimachi/textro99-proto` | registry `https://npm.pkg.github.com` |
| C# | NuGet（GitHub Packages） | `Textro99.Proto` | netstandard2.1 / System.Text.Json |

利用側（server/web/unity）は**バージョンを固定して参照**し、任意のタイミングで上げる（勝手に最新が降ってこない）。

### 各言語の取り込み

**Go（server）**
```bash
go get github.com/Okashimachi/Textro99-Proto/proto@v0.2.0
```
```go
import proto "github.com/Okashimachi/Textro99-Proto/proto"
```
private リポジトリの場合は `GOPRIVATE=github.com/Okashimachi/*` を設定し、git は SSH 経由で解決する。

**TS（web）** — `.npmrc` に GitHub Packages スコープを設定:
```
@okashimachi:registry=https://npm.pkg.github.com
```
```bash
npm install @okashimachi/textro99-proto@0.2.0
```
```ts
import type { MatchStart, CustomerArrived, OrderServed } from "@okashimachi/textro99-proto";
```
型はソース（`types.ts`）をそのまま同梱する（ビルドステップ無し）。

**C#（unity）** — NuGet source に GitHub Packages を追加:
```bash
dotnet add package Textro99.Proto --version 0.2.0
```
Unity で Newtonsoft.Json を使う場合は、消費側で命名ポリシーを camelCase に合わせる（属性名は camelCase 固定なので整合する）。

## バージョン運用（セマンティックバージョン）

契約（メッセージ名・フィールド・型・enum 値・GameParameters 公開サブセット）を変更したら、必ずタグを打つ。

- **major**（`vX.0.0`）: 破壊的変更＝フィールド削除・意味変更・型変更・enum 値変更。**全リポジトリ同期移行**。変更前に人間（りーせ）承認が必須（AGENTS 1.1）。
- **minor**（`v0.X.0`）: 後方互換な追加＝新メッセージ・省略可能フィールドの追加。
- **patch**（`v0.0.X`）: コメント・ドキュメント・非契約の修正のみ。

タグは3言語共通で1つ（例 `v0.1.0`）。npm/NuGet の `version` と git タグを一致させる。

```bash
git tag v0.2.0 && git push origin v0.2.0
```

## 互換表（どのバージョンの組で動くか）

| proto | server | web | unity | 備考 |
|---|---|---|---|---|
| `v0.1.0` | — | — | — | 旧「テキストロ99」（寿司・直接攻撃型）初版。**廃止** |
| `v0.2.0` | （移行中） | （移行中） | （移行中） | **たこ焼き経営バトロワへ全面刷新（破壊的）**。攻撃/相殺/コンボ/ダケン/KO 系を全廃し、客/注文/評価/信用/フェーズ/火力/下位淘汰へ置換 |

> 開発中の "動かない" の大半はバージョン不整合。上げるときはこの表を更新する。

## メッセージ一覧（索引 / 詳細は正典ドキュメント）

**C2S（3）**: `OrderServed` · `MatchmakingJoin` · `MatchmakingLeave`
※ 試合中は実質 `OrderServed` のみ。「完成報告（1個ごと）」「焦げ報告」「離脱報告」「脱落報告」は作らない（サーバー自律確定。プロトコル仕様 0章）

**S2C（12）**: `MatchStart` · `CustomerArrived` · `CustomerLeft` · `CreditUpdate` · `EvaluationUpdate` · `DifficultyUpdate` · `PhaseChange` · `StoreListUpdate` · `ForcedEliminationWarning` · `StoreEliminated` · `MatchEnd` · `MatchmakingStatus`

### 確定事項（v0.2.0・たこ焼き版）

- 判定の権威はサーバー。クライアントは**打鍵の正誤判定＋その集計（提供完了/精度/速度）と表示のみ**。離脱・脱落・お題単語発行・評価/信用/下位淘汰はサーバーが確定。
- `MatchStart.selfStoreId` で `stores[]` の中の自分を特定する。旧 `Welcome` は廃止（試合前に自ID要る C2S が無いため）。
- `CustomerArrived` のペイロードは `CustomerView`（`customerId` `attribute` `orderCount` `words[]` `patienceMaxMs`）。**お題単語はサーバー発行**。
- `OrderCount` = **打つ単語数**。単語の難度は火力（`Heat` / `DifficultyUpdate.heatLevel`）で決まる（個数と難度は分離）。
- `CustomerLeft.reason`（`Timeout`）/ `CreditUpdate.reason`（`CustomerLeft`）は **enum**。信用は離脱でのみ減少・回復なし。
- 脱落は `StoreEliminated.reason`＝`SelfCollapse`（信用0）/ `Cull`（下位淘汰）。**最終順位は脱落順のみ**（`MatchEnd.finalRank`、評価は使わない）。
- `StoreListUpdate`（99店概況の低頻度フルスナップ）＝戦況ミニ盤面用。帯域対策の差分版（`StoreDelta`）は将来追加（プロトコル仕様 3.1）。
- `GameParametersPublicSubset` の on-wire 公開項目は暫定3つ: `matchTimeLimitMs` · `initialLife` · `maxStores`。フルスキーマはサーバー内部に留める（将来 proto 共有型化＝別issue）。
