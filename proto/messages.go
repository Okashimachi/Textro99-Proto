// Package proto は textro99 の WebSocket 契約（メッセージDTO）を Go で表現する。
//
// 【このパッケージの位置づけ】
// ここが契約の単一ソース（正典）。server(Go) はこの Go モジュールを参照し、
// web(TS) は ts/types.ts、unity(C#) は csharp/ の class を、同じ形の手ミラーとして参照する。
// 3言語のどれか1つを変えたら3言語すべてを同じ変更で揃える（AGENTS §2）。
//
// フィールドの追加・変更・削除は人間（りーせ）の承認を得てから行う（AGENTS 1.1/1.2）。
// 破壊的変更（削除・意味変更・型変更）は major を上げ、README 互換表を更新してタグを打つ。
//
// json タグは camelCase で TS/C# 側と一致させる。判定の権威は常にサーバー側にあり、
// クライアントは打鍵判定と表示のみを行う（プロトコル仕様 0章 設計原則）。
//
// 正典ドキュメント: Textro99-Docs/02_共通仕様/01_プロトコル仕様.md
// （GameParameters は Textro99-Docs/03_サーバー仕様/04_パラメータ仕様.md）。
package proto

import "encoding/json"

// ── 共通型 ────────────────────────────────────────────────

type (
	// PlayerId はプレイヤーの一意識別子。
	PlayerId = string
	// MatchId は1試合の一意識別子。
	MatchId = string
	// DakenId はサーバー発行のダケンインスタンス一意識別子。
	DakenId = string
	// WarningId は攻撃予告（AttackIncoming）の一意識別子。
	WarningId = string
)

// DakenType はダケンの出自種別。
type DakenType string

const (
	DakenNormal    DakenType = "Normal"    // 経過時間・自分のコンボに応じて自然出題
	DakenEnemySent DakenType = "EnemySent" // 被弾により自分のキューへ追加
	DakenTrap      DakenType = "Trap"      // トラップダケン（煽り長文ペナルティ）
)

// DakenInstance は1つの出題単位。難易度・制限時間・発行時刻はサーバーが確定する。
type DakenInstance struct {
	DakenId              DakenId   `json:"dakenId"`
	Type                 DakenType `json:"type"`
	Text                 string    `json:"text"`                 // 表示・打鍵対象の文字列
	DifficultyLevel      int       `json:"difficultyLevel"`      // 実効難易度段階（0〜10）
	TimeLimitMs          int       `json:"timeLimitMs"`          // このダケン固有の制限時間
	IssuedAtServerTimeMs int64     `json:"issuedAtServerTimeMs"` // サーバー基準の発行時刻（試合開始起点の単調ms）
}

// PlayerSummary は99人ミニ盤面等に使う他プレイヤーの簡易状態。
type PlayerSummary struct {
	PlayerId        PlayerId `json:"playerId"`
	DisplayName     string   `json:"displayName"`
	ComboValue      int      `json:"comboValue"`
	DakenStackCount int      `json:"dakenStackCount"`
	DakenStackLimit int      `json:"dakenStackLimit"`
	BadgeCount      int      `json:"badgeCount"`
	Alive           bool     `json:"alive"`
}

// GameParametersPublicSubset はクライアント表示に必要な範囲のみの公開サブセット。
// これが GameParameters の唯一の on-wire 契約。フルスキーマ（威力係数など内部通貨）は
// サーバー内部の rules パッケージにのみ持ち、ここには公開しない（AGENTS §4）。
type GameParametersPublicSubset struct {
	StackLimit             int `json:"stackLimit"`             // stack.limit（X/20 表示用）
	TrapTriggerInterval    int `json:"trapTriggerInterval"`    // stack.trapTriggerInterval
	PersonalDifficultyStep int `json:"personalDifficultyStep"` // combo.personalDifficultyStep
	DifficultyMaxLevel     int `json:"difficultyMaxLevel"`     // difficulty.maxLevel
}

// ── メッセージ封筒 ────────────────────────────────────────
//
// WS 上は {"type": "<MessageName>", "payload": {...}} の JSON タグ付き封筒で送受信する。
// Type で振り分け、Payload を個別 struct へ Unmarshal する。

type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// メッセージ種別タグ（Envelope.Type に入る値）。
const (
	// C2S
	TypeDakenClearReport = "DakenClearReport"
	TypeAttackRequest    = "AttackRequest"
	TypeStrategySelect   = "StrategySelect"
	TypeMatchmakingJoin  = "MatchmakingJoin"
	TypeMatchmakingLeave = "MatchmakingLeave"

	// S2C
	TypeWelcome           = "Welcome"
	TypeMatchStart        = "MatchStart"
	TypeDakenIssued       = "DakenIssued"
	TypeDakenExpired      = "DakenExpired"
	TypeComboUpdated      = "ComboUpdated"
	TypeDifficultyUpdated = "DifficultyUpdated"
	TypeAttackIncoming    = "AttackIncoming"
	TypeAttackFailed      = "AttackFailed"
	TypeOffsetResolved    = "OffsetResolved"
	TypeDakenStackUpdated = "DakenStackUpdated"
	TypeKoNotified        = "KoNotified"
	TypePlayerListUpdated = "PlayerListUpdated"
	TypePlayerListDelta   = "PlayerListDelta"
	TypeGameOver          = "GameOver"
	TypeMatchmakingStatus = "MatchmakingStatus"
)

// ── C2S メッセージ ───────────────────────────────────────
//
// 送らないもの：ダケン時間切れ報告・脱落報告（いずれもサーバー自律確定。0章3-4）。

// DakenClearReport はクライアントのローカル判定で1ダケンの入力を完了した瞬間に送る。
// サーバーは dakenId が現在発行中のものか、elapsedMs が整合するかを検証するのみ。
type DakenClearReport struct {
	DakenId   DakenId `json:"dakenId"`
	IsMiss    bool    `json:"isMiss"`    // missCount>0 の冗長フィールド。正典は missCount
	MissCount int     `json:"missCount"` //
	ElapsedMs int     `json:"elapsedMs"` // 主に表示・統計用。整合権威はサーバーの発行→受信実時間
}

// AttackRequest は Enter 押下時に送る。ConsumedCombo は将来の部分消費UI用フィールドで、
// 現状サーバーは無視し保持コンボ量を全消費する（Enter=全消費）。
type AttackRequest struct {
	ConsumedCombo int `json:"consumedCombo"`
}

// StrategySelect は 0〜9 キー押下／試合前の初期作戦選択時に送る。未選択時の既定は 4（ランダム）。
type StrategySelect struct {
	StrategyId int `json:"strategyId"` // 0-9
}

// MatchmakingJoin はマッチングキュー参加操作時に送る。
type MatchmakingJoin struct{}

// MatchmakingLeave はキュー離脱操作時に送る。
type MatchmakingLeave struct{}

// ── S2C メッセージ ───────────────────────────────────────

// Welcome は接続確立直後に本人へ1回配信し、自分の PlayerId を通知する。
// マッチング待機中から StrategySelect を送れるよう、MatchStart より前に自分のIDを確定させる。
type Welcome struct {
	PlayerId PlayerId `json:"playerId"`
}

// MatchStart はマッチング成立・試合開始時に配信する初期状態。
type MatchStart struct {
	MatchId      MatchId                    `json:"matchId"`
	SelfPlayerId PlayerId                   `json:"selfPlayerId"` // players[] の中で自分がどれか
	Players      []PlayerSummary            `json:"players"`
	InitialDaken DakenInstance              `json:"initialDaken"`
	Parameters   GameParametersPublicSubset `json:"parameters"`
}

// DakenIssued は次ダケン提示（1要素）または被弾・トラップ発生時（複数要素）に配信する。
// 1回の被弾で複数ダケンを一括送出するため配列。
type DakenIssued struct {
	Daken []DakenInstance `json:"daken"`
}

// DakenExpired はサーバーが時間切れを検知した瞬間に配信する（クライアント報告を待たない）。
type DakenExpired struct {
	DakenId DakenId `json:"dakenId"`
}

// ComboReason は ComboUpdated の変化理由。
type ComboReason string

const (
	ComboClear    ComboReason = "Clear"    // ノーミスクリアによる加算
	ComboMiss     ComboReason = "Miss"     // ミスタイプによる減衰
	ComboConsumed ComboReason = "Consumed" // 攻撃発動による消費
)

// ComboUpdated はコンボが変化するたびに配信する。
type ComboUpdated struct {
	ComboValue int         `json:"comboValue"`
	Delta      int         `json:"delta"`
	Reason     ComboReason `json:"reason"`
}

// DifficultyUpdated は全体難易度上昇時・個人コンボ連動難易度変化時に配信する。
type DifficultyUpdated struct {
	GlobalLevel    int `json:"globalLevel"`
	PersonalLevel  int `json:"personalLevel"`
	EffectiveLevel int `json:"effectiveLevel"` // min(global+personal, maxLevel)
}

// AttackIncoming は AttackRequest の解決でターゲットが確定した瞬間に被弾側へ配信する予告。
// Power は威力単位（内部通貨）。着弾ダケン個数への変換は着弾時に行う。
type AttackIncoming struct {
	WarningId  WarningId `json:"warningId"`
	AttackerId PlayerId  `json:"attackerId"`
	Power      int       `json:"power"`
	GraceMs    int       `json:"graceMs"`
}

// AttackFailReason は AttackFailed の理由。
type AttackFailReason string

const (
	FailNoTarget AttackFailReason = "NoTarget" // 対象不成立（生存者が自分だけ等）
	FailNoCombo  AttackFailReason = "NoCombo"  // コンボ0で発動
)

// AttackFailed は AttackRequest が発動しなかった時に攻撃者本人へ配信する。コンボは消費されない。
type AttackFailed struct {
	Reason AttackFailReason `json:"reason"`
}

// OffsetResolved は相殺判定が確定した瞬間に配信する。
// OffsetAmount は威力単位、RemainderDakenCount は変換後の着弾個数。
// 余剰の撃ち返しが成立した場合のみ CounterAttackWarningId で新規予告を紐付ける
// （撃ち返し先が不成立の場合は余剰は消失し null）。
type OffsetResolved struct {
	WarningId              WarningId  `json:"warningId"`
	OffsetAmount           int        `json:"offsetAmount"`
	RemainderDakenCount    int        `json:"remainderDakenCount"`
	CounterAttackWarningId *WarningId `json:"counterAttackWarningId,omitempty"`
}

// DakenStackUpdated はスタック増減のたびに配信する。TrapPending はトラップ誘発待ちの有無。
type DakenStackUpdated struct {
	Count       int  `json:"count"`
	Limit       int  `json:"limit"`
	TrapPending bool `json:"trapPending"`
}

// KoNotified は脱落確定時に全員へ配信する。
// AttackerId が nil の脱落は自滅（時間切れ積み残し／トラップミスのみで上限到達）で
// KO実行者が居ないケース。その場合 BadgesTransferred=0 で脱落者のバッジは消滅する。
type KoNotified struct {
	AttackerId        *PlayerId `json:"attackerId"` // null=自滅（KO実行者なし）
	VictimId          PlayerId  `json:"victimId"`
	BadgesTransferred int       `json:"badgesTransferred"`
}

// PlayerListUpdated は生存人数変化時・定期スナップショット時に配信するフルスナップ。
// 帯域が重い（O(N^2)）ため高頻度では使わず、低頻度スナップ用。高頻度更新は PlayerListDelta（3.1）。
type PlayerListUpdated struct {
	Players    []PlayerSummary `json:"players"`
	AliveCount int             `json:"aliveCount"`
}

// PlayerDelta は前回から変化したフィールドのみを持つ差分。nil のフィールドは変化なし。
// DisplayName は MatchStart で初回配布済みのため差分には含めない。
type PlayerDelta struct {
	PlayerId   PlayerId `json:"playerId"`
	StackRatio *int     `json:"stackRatio,omitempty"` // count/limit の量子化段階
	BadgeCount *int     `json:"badgeCount,omitempty"`
	Alive      *bool    `json:"alive,omitempty"`
}

// PlayerListDelta は帯域対策版。変化プレイヤーのみを送る（3.1）。
type PlayerListDelta struct {
	Changed    []PlayerDelta `json:"changed"`
	AliveCount int           `json:"aliveCount"`
}

// TypingStats はリザルトのタイプ統計。
type TypingStats struct {
	TotalDakenCleared int `json:"totalDakenCleared"`
	TotalMiss         int `json:"totalMiss"`
	MaxCombo          int `json:"maxCombo"`
	ElapsedMs         int `json:"elapsedMs"`
}

// GameOver は自分の脱落確定時・優勝確定時に配信する。Rank==1 で優勝、それ以外は脱落。
type GameOver struct {
	Rank            int         `json:"rank"`
	KoCount         int         `json:"koCount"`
	FinalBadgeCount int         `json:"finalBadgeCount"`
	TypingStats     TypingStats `json:"typingStats"`
}

// MatchmakingStatus は待機プール人数変化時に待機者へ配信する。
// CountdownMs はカウントダウン中のみ入る（Waiting 中は nil）。
type MatchmakingStatus struct {
	WaitingCount int  `json:"waitingCount"`
	MinPlayers   int  `json:"minPlayers"`
	CountdownMs  *int `json:"countdownMs,omitempty"`
}
