# textro99-proto

「テキストロ99」（99人バトルロイヤル型タイピングゲーム）の **プロトコル定義＝全リポジトリの唯一の共有契約**。
server(Go) / web(TS) / unity(C#) は、このリポジトリの型を各言語で参照して同一の WebSocket エンドポイントに接続する。

- ルール・責務・禁止事項の正典 → [AGENTS.md](./AGENTS.md)
- メッセージ仕様（どのイベントがいつ飛ぶか）の正典 → `Textro99-Docs/02_共通仕様/01_プロトコル仕様.md`
- GameParameters スキーマの正典 → `Textro99-Docs/03_サーバー仕様/04_パラメータ仕様.md`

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
go get github.com/Okashimachi/Textro99-Proto/proto@v0.1.0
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
npm install @okashimachi/textro99-proto@0.1.0
```
```ts
import type { MatchStart, KoNotified } from "@okashimachi/textro99-proto";
```
型はソース（`types.ts`）をそのまま同梱する（ビルドステップ無し）。

**C#（unity）** — NuGet source に GitHub Packages を追加:
```bash
dotnet add package Textro99.Proto --version 0.1.0
```
Unity で Newtonsoft.Json を使う場合は、消費側で命名ポリシーを camelCase に合わせる（属性名は camelCase 固定なので整合する）。

## バージョン運用（セマンティックバージョン）

契約（メッセージ名・フィールド・型・enum 値・GameParameters 公開サブセット）を変更したら、必ずタグを打つ。

- **major**（`vX.0.0`）: 破壊的変更＝フィールド削除・意味変更・型変更・enum 値変更。**全リポジトリ同期移行**。変更前に人間（りーせ）承認が必須（AGENTS 1.1）。
- **minor**（`v0.X.0`）: 後方互換な追加＝新メッセージ・省略可能フィールドの追加。
- **patch**（`v0.0.X`）: コメント・ドキュメント・非契約の修正のみ。

タグは3言語共通で1つ（例 `v0.1.0`）。npm/NuGet の `version` と git タグを一致させる。

```bash
git tag v0.1.0 && git push origin v0.1.0
```

## 互換表（どのバージョンの組で動くか）

| proto | server | web | unity | 備考 |
|---|---|---|---|---|
| `v0.1.0` | （未リリース） | （未リリース） | （未リリース） | 初版。Go draft を正典昇格。KoNotified.attackerId を nullable 化 |

> 開発中の "動かない" の大半はバージョン不整合。上げるときはこの表を更新する。

## メッセージ一覧（索引 / 詳細は正典ドキュメント）

**C2S（5）**: `DakenClearReport` · `AttackRequest` · `StrategySelect` · `MatchmakingJoin` · `MatchmakingLeave`
※「時間切れ報告」「脱落報告」は作らない（サーバー自律確定。プロトコル仕様 0章3-4）

**S2C（15）**: `Welcome` · `MatchStart` · `DakenIssued` · `DakenExpired` · `ComboUpdated` · `DifficultyUpdated` · `AttackIncoming` · `AttackFailed` · `OffsetResolved` · `DakenStackUpdated` · `KoNotified` · `PlayerListUpdated` · `PlayerListDelta` · `GameOver` · `MatchmakingStatus`

### 確定事項（正典ドキュメントへの追記が必要な差分）

- `KoNotified.attackerId` は **nullable**。`null` = KO実行者なし（自滅：時間切れ積み残し／トラップミスのみで上限到達）。その場合 `badgesTransferred = 0` で脱落者のバッジは消滅。`null` はキー省略ではなく**明示送出**する。
- `Welcome { playerId }` は接続直後に本人へ1回。`MatchStart` より前に自分のIDを確定させ、マッチング待機中から `StrategySelect` を送れるようにする。
- `MatchStart.selfPlayerId` で `players[]` の中の自分を特定する。
- `PlayerListDelta { changed: PlayerDelta[], aliveCount }` / `PlayerDelta`（変化フィールドのみ）を帯域対策として予約（プロトコル仕様 3.1）。高頻度更新は Delta、低頻度フルスナップは `PlayerListUpdated`。
- `GameParametersPublicSubset` の on-wire 公開項目は4つ: `stackLimit` · `trapTriggerInterval` · `personalDifficultyStep` · `difficultyMaxLevel`。フルスキーマ（威力係数など内部通貨）はサーバー内部の rules に留める。
