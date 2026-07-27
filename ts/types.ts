// textro99（たこ焼き経営バトロワ型タイピングゲーム）WebSocket 契約（メッセージDTO）の TypeScript ミラー。
//
// これは proto/messages.go（Go 正典）の手ミラー。3言語のどれか1つを変えたら
// 3言語すべてを同じ変更で揃える（AGENTS §2）。json は camelCase（TSはネイティブ）。
// 判定の権威は常にサーバー側。クライアントは打鍵の正誤判定＋その集計と表示のみ（プロトコル仕様 0章）。
// 離脱・脱落・お題単語発行・評価/信用/下位淘汰はすべてサーバーが確定する。
//
// 正典ドキュメント: Textro99-Docs/02_共通仕様/02_プロトコル仕様.md

// ── 共通ID ────────────────────────────────────────────────

export type StoreId = string; // 店舗（＝プレイヤー）
export type CustomerId = string; // 客
export type MatchId = string;

// ── 列挙 ──────────────────────────────────────────────────

export type CustomerAttribute = "Normal" | "Bonus" | "Claimer" | "Buzz";
export type Phase = "Early" | "Mid" | "Late";
export type EliminationReason = "SelfCollapse" | "Cull";
export type LeaveReason = "Timeout";
export type CreditReason = "CustomerLeft";

// ── 共通DTO ────────────────────────────────────────────────

// 99店概況（戦況ミニ盤面）の最小サブセット。
export interface StoreSummary {
  storeId: StoreId;
  displayName: string;
  evalNormalized: number; // 0..1（量子化して送ってよい）
  rank: number;
  creditLife: number;
  alive: boolean;
}

// 来店した客の情報（CustomerArrived のペイロードそのもの）。属性は初回のみ、以降はID参照。
export interface CustomerView {
  customerId: CustomerId;
  attribute: CustomerAttribute;
  orderCount: number; // = 打つ単語数
  words: string[]; // お題単語（サーバー発行）
  patienceMaxMs: number;
}

// リザルトの統計。
export interface MatchStats {
  servedCount: number;
  avgAccuracy: number; // 0..1
  avgElapsedMs: number;
}

// GameParameters の唯一の on-wire 契約（公開サブセット）。フルスキーマはサーバー内部（AGENTS §4）。
export interface GameParametersPublicSubset {
  matchTimeLimitMs: number;
  initialLife: number;
  maxStores: number;
}

// ── 封筒 ── {"type":"...","payload":{...}}（camelCase・text frame）
export interface Envelope {
  type: string;
  payload: unknown; // 実際は下記メッセージ型のいずれか
}

// メッセージ種別タグ（Envelope.type に入る値）。
export const MessageType = {
  // C2S
  OrderServed: "OrderServed",
  MatchmakingJoin: "MatchmakingJoin",
  MatchmakingLeave: "MatchmakingLeave",
  // S2C
  MatchStart: "MatchStart",
  CustomerArrived: "CustomerArrived",
  CustomerLeft: "CustomerLeft",
  CreditUpdate: "CreditUpdate",
  EvaluationUpdate: "EvaluationUpdate",
  DifficultyUpdate: "DifficultyUpdate",
  PhaseChange: "PhaseChange",
  StoreListUpdate: "StoreListUpdate",
  ForcedEliminationWarning: "ForcedEliminationWarning",
  StoreEliminated: "StoreEliminated",
  MatchEnd: "MatchEnd",
  MatchmakingStatus: "MatchmakingStatus",
} as const;

// ── C2S メッセージ ───────────────────────────────────────
// 送らないもの：完成報告・焦げ報告・離脱報告・脱落報告（サーバーが自律確定）。

export interface OrderServed {
  customerId: CustomerId;
  elapsedMs: number; // 1注文を打ち切った所要（クライアント計測）
  missCount: number; // 1注文のミス総数
  clientTimestamp: number; // 同時脱落のタイブレーク等
}

export type MatchmakingJoin = Record<string, never>;
export type MatchmakingLeave = Record<string, never>;

// ── S2C メッセージ ───────────────────────────────────────

export interface MatchStart {
  matchId: MatchId;
  selfStoreId: StoreId;
  params: GameParametersPublicSubset;
  phase: Phase;
  stores: StoreSummary[];
}

// CustomerArrived のペイロードは CustomerView そのもの。
export type CustomerArrived = CustomerView;

export interface CustomerLeft {
  customerId: CustomerId;
  reason: LeaveReason;
}

export interface CreditUpdate {
  life: number;
  delta: number;
  reason: CreditReason;
}

export interface EvaluationUpdate {
  evalRaw: number;
  normalized: number; // 0..1
  rank: number;
  aliveCount: number;
}

export interface DifficultyUpdate {
  heatLevel: number;
}

export interface PhaseChange {
  phase: Phase;
}

// 99店概況の低頻度フルスナップ（差分版は将来の帯域対策）。
export interface StoreListUpdate {
  stores: StoreSummary[];
  aliveCount: number;
}

export interface ForcedEliminationWarning {
  untilTick: number;
  thresholdPct: number;
}

export interface StoreEliminated {
  storeId: StoreId;
  reason: EliminationReason;
  finalRank: number;
}

export interface MatchEnd {
  finalRank: number;
  stats: MatchStats;
}

export interface MatchmakingStatus {
  waitingCount: number;
  minPlayers: number;
  countdownMs?: number; // カウントダウン中のみ
}
