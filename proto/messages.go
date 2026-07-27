// Package proto は textro99（たこ焼き経営バトロワ型タイピングゲーム）の WebSocket 契約
// （メッセージDTO）を Go で表現する。ここが契約の単一ソース（正典）。
//
// server(Go) はこの Go モジュールを参照し、web(TS) は ts/types.ts、unity(C#) は csharp/ の class を、
// 同じ形の手ミラーとして参照する。3言語のどれか1つを変えたら3言語すべてを同じ変更で揃える（AGENTS §2）。
//
// フィールドの追加・変更・削除は人間（りーせ）の承認を得てから行う（AGENTS §1.1/1.2）。
// 破壊的変更（削除・意味変更・型変更）は major を上げ、README 互換表を更新してタグを打つ。
//
// json タグは camelCase で TS/C# 側と一致させる。判定の権威は常にサーバー側にあり、
// クライアントは打鍵の正誤判定＋その集計（提供完了/精度/速度の計測）と表示のみを行う
// （プロトコル仕様 0章）。離脱・脱落・お題単語発行・評価/信用/下位淘汰はすべてサーバーが確定する。
//
// 正典ドキュメント: Textro99-Docs/02_共通仕様/02_プロトコル仕様.md
// （GameParameters は Textro99-Docs/02_共通仕様/03_パラメータ仕様.md）。
package proto

import "encoding/json"

// ── 共通ID ────────────────────────────────────────────────
type (
	// StoreId は店舗（＝プレイヤー）の一意識別子。
	StoreId = string
	// CustomerId は客の一意識別子。
	CustomerId = string
	// MatchId は1試合の一意識別子。
	MatchId = string
)

// ── 列挙 ──────────────────────────────────────────────────

// CustomerAttribute は客の性質。試合中不変。
type CustomerAttribute string

const (
	AttrNormal  CustomerAttribute = "Normal"  // 標準。評価への効きは標準
	AttrBonus   CustomerAttribute = "Bonus"   // プラス系（ヒョウ柄おばちゃん等）。満足時に軽い評価加点
	AttrClaimer CustomerAttribute = "Claimer" // クレーマー。評価にマイナス寄与（中盤解禁・減点は加点より大きい非対称）
	AttrBuzz    CustomerAttribute = "Buzz"    // JK。成功・失敗とも評価に大きく影響。注文個数/難度も高い
)

// Phase は試合の局面。生存数と経過時間の両軸、どちらか先で移行（サーバー権威）。
type Phase string

const (
	PhaseEarly Phase = "Early" // 序盤（開店ブースト）。評価が跳ねやすくクレーマー来店なし
	PhaseMid   Phase = "Mid"   // 中盤（通常営業）。クレーマー解禁・火力が緩やかに上昇
	PhaseLate  Phase = "Late"  // 終盤（早期決戦）。我慢ゲージ短縮＋火力急上昇・全属性来店
)

// EliminationReason は脱落理由。
type EliminationReason string

const (
	ElimSelfCollapse EliminationReason = "SelfCollapse" // 自滅（信用0）
	ElimCull         EliminationReason = "Cull"         // 強制（下位淘汰 storm）
)

// LeaveReason は客が離脱した理由。現状は我慢ゲージ切れのみ。
type LeaveReason string

const (
	LeaveTimeout LeaveReason = "Timeout" // 我慢ゲージ0で離脱
)

// CreditReason は信用（ライフ）が変化した理由。信用は客の離脱でのみ減少・回復なし。
type CreditReason string

const (
	CreditCustomerLeft CreditReason = "CustomerLeft" // 客の離脱による減少
)

// ── 共通DTO ────────────────────────────────────────────────

// StoreSummary は99店概況（戦況表示）用の他店簡易サマリー。StoreListUpdate で配る最小サブセット。
type StoreSummary struct {
	StoreId        StoreId `json:"storeId"`
	DisplayName    string  `json:"displayName"`
	EvalNormalized float64 `json:"evalNormalized"` // 0..1（量子化して送ってよい）
	Rank           int     `json:"rank"`
	CreditLife     int     `json:"creditLife"`
	Alive          bool    `json:"alive"`
}

// CustomerView は来店した客の情報。CustomerArrived のペイロードそのもの。
// 属性は初回（来店時）のみ。以降は customerId 参照（不変）。
type CustomerView struct {
	CustomerId    CustomerId        `json:"customerId"`
	Attribute     CustomerAttribute `json:"attribute"`
	OrderCount    int               `json:"orderCount"` // = 打つ単語数
	Words         []string          `json:"words"`      // お題単語（サーバー発行）
	PatienceMaxMs int               `json:"patienceMaxMs"`
}

// MatchStats はリザルトの統計。
type MatchStats struct {
	ServedCount  int     `json:"servedCount"`  // 提供した注文数
	AvgAccuracy  float64 `json:"avgAccuracy"`  // 平均精度 0..1
	AvgElapsedMs int     `json:"avgElapsedMs"` // 1注文あたり平均所要ms
}

// GameParametersPublicSubset は GameParameters のうちクライアント表示に必要な範囲のみ。
// これが GameParameters の唯一の on-wire 契約。フルスキーマはサーバー内部に持つ（AGENTS §4）。
// 含める範囲は暫定（実装時に調整）。
type GameParametersPublicSubset struct {
	MatchTimeLimitMs int `json:"matchTimeLimitMs"` // 試合の制限時間（表示・残り時間）
	InitialLife      int `json:"initialLife"`      // 初期信用（ライフゲージ最大の表示）
	MaxStores        int `json:"maxStores"`        // 店舗数上限（99）
}

// ── メッセージ封筒 ────────────────────────────────────────
//
// WS 上は {"type": "<MessageName>", "payload": {...}} の JSON タグ付き封筒（text frame）で送受信する。
// Type で振り分け、Payload を個別 struct へ Unmarshal する。

type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// メッセージ種別タグ（Envelope.Type に入る値）。
const (
	// C2S（試合中は実質 OrderServed のみ）
	TypeOrderServed      = "OrderServed"
	TypeMatchmakingJoin  = "MatchmakingJoin"
	TypeMatchmakingLeave = "MatchmakingLeave"

	// S2C
	TypeMatchStart               = "MatchStart"
	TypeCustomerArrived          = "CustomerArrived"
	TypeCustomerLeft             = "CustomerLeft"
	TypeCreditUpdate             = "CreditUpdate"
	TypeEvaluationUpdate         = "EvaluationUpdate"
	TypeDifficultyUpdate         = "DifficultyUpdate"
	TypePhaseChange              = "PhaseChange"
	TypeStoreListUpdate          = "StoreListUpdate"
	TypeForcedEliminationWarning = "ForcedEliminationWarning"
	TypeStoreEliminated          = "StoreEliminated"
	TypeMatchEnd                 = "MatchEnd"
	TypeMatchmakingStatus        = "MatchmakingStatus"
)

// ── C2S メッセージ ───────────────────────────────────────
//
// 送らないもの：完成報告（1個ごと）・焦げ報告・離脱報告・脱落報告 — いずれもサーバーが自律確定
// するため存在しない（プロトコル仕様 0章）。

// OrderServed は注文N個の単語を打ち切った瞬間に送る。サーバーはサニティ検証後、精度/速度から
// 提供スコアを算出して評価EMAへ反映し、対応中の客を行列から除去する。
type OrderServed struct {
	CustomerId      CustomerId `json:"customerId"`
	ElapsedMs       int        `json:"elapsedMs"`       // 1注文を打ち切った所要（クライアント計測）
	MissCount       int        `json:"missCount"`       // 1注文のミス総数（クライアント計測）
	ClientTimestamp int64      `json:"clientTimestamp"` // 同時脱落のタイブレーク等に使用
}

// MatchmakingJoin はマッチングキュー参加操作時に送る。
type MatchmakingJoin struct{}

// MatchmakingLeave はキュー離脱操作時に送る。
type MatchmakingLeave struct{}

// ── S2C メッセージ ───────────────────────────────────────

// MatchStart は試合開始時の初期状態。自店ID・公開パラメータ・初期フェーズ・全店概況を配る。
type MatchStart struct {
	MatchId     MatchId                    `json:"matchId"`
	SelfStoreId StoreId                    `json:"selfStoreId"` // stores[] の中で自分がどれか
	Params      GameParametersPublicSubset `json:"params"`
	Phase       Phase                      `json:"phase"`
	Stores      []StoreSummary             `json:"stores"`
}

// CustomerArrived は客の来店（自店の行列に追加）を通知する。ペイロードは CustomerView そのもの。
type CustomerArrived = CustomerView

// CustomerLeft は我慢ゲージ切れによる離脱を通知する（サーバー権威）。
type CustomerLeft struct {
	CustomerId CustomerId  `json:"customerId"`
	Reason     LeaveReason `json:"reason"`
}

// CreditUpdate は信用（ライフ）が変化した時に配信する。信用は離脱でのみ減少・回復なし。
type CreditUpdate struct {
	Life   int          `json:"life"`
	Delta  int          `json:"delta"`
	Reason CreditReason `json:"reason"`
}

// EvaluationUpdate は自店の評価スコア・順位をティックで配信する。
type EvaluationUpdate struct {
	EvalRaw    float64 `json:"evalRaw"`
	Normalized float64 `json:"normalized"` // 生存店内パーセンタイル 0..1
	Rank       int     `json:"rank"`
	AliveCount int     `json:"aliveCount"`
}

// DifficultyUpdate は火力（難易度）更新をティックで配信する（全店共通）。
type DifficultyUpdate struct {
	HeatLevel int `json:"heatLevel"`
}

// PhaseChange はフェーズ移行時に配信する。
type PhaseChange struct {
	Phase Phase `json:"phase"`
}

// StoreListUpdate は99店概況の低頻度フルスナップ（戦況ミニ盤面用・全店共通）。
// 帯域が重い（O(N^2)）ため高頻度では使わない。差分版（StoreDelta）は将来の帯域対策で追加（proto仕様 3.1）。
type StoreListUpdate struct {
	Stores     []StoreSummary `json:"stores"`
	AliveCount int            `json:"aliveCount"`
}

// ForcedEliminationWarning は下位淘汰（storm）の予告をティックで配信する。
type ForcedEliminationWarning struct {
	UntilTick    int     `json:"untilTick"`    // 実行までの残りティック
	ThresholdPct float64 `json:"thresholdPct"` // 強制脱落させる正規化評価下位の割合
}

// StoreEliminated は脱落確定時に全員へ配信する。自店なら → リザルト遷移、他店なら → 盤面更新。
type StoreEliminated struct {
	StoreId   StoreId           `json:"storeId"`
	Reason    EliminationReason `json:"reason"`
	FinalRank int               `json:"finalRank"`
}

// MatchEnd は試合終了時に自店へ配信する。最終順位は脱落順のみで決まる（評価は使わない）。
type MatchEnd struct {
	FinalRank int        `json:"finalRank"`
	Stats     MatchStats `json:"stats"`
}

// MatchmakingStatus は待機プール人数変化時に待機者へ配信する。
// CountdownMs はカウントダウン中のみ入る（Waiting 中は nil）。
type MatchmakingStatus struct {
	WaitingCount int  `json:"waitingCount"`
	MinPlayers   int  `json:"minPlayers"`
	CountdownMs  *int `json:"countdownMs,omitempty"`
}
