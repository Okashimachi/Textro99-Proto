// textro99 WebSocket 契約（メッセージDTO）の C# ミラー。
//
// これは proto/messages.go（Go 正典）の手ミラー。3言語のどれか1つを変えたら
// 3言語すべてを同じ変更で揃える（AGENTS §2）。json は camelCase（JsonPropertyName で明示）。
// 判定の権威は常にサーバー側。クライアントは打鍵判定と表示のみ（プロトコル仕様 0章）。
//
// シリアライザは System.Text.Json を前提とする。Unity で Newtonsoft.Json を使う場合は
// 消費側でマッピングを合わせること（属性名は camelCase なので命名ポリシー差し替えでも整合する）。
//
// 正典ドキュメント: Textro99-Docs/02_共通仕様/01_プロトコル仕様.md

using System.Collections.Generic;
using System.Text.Json.Serialization;

namespace Textro99.Proto;

// ── 共通型 ────────────────────────────────────────────────

// PlayerId / MatchId / DakenId / WarningId は string のエイリアス相当（C# では素の string を使う）。

[JsonConverter(typeof(JsonStringEnumConverter))]
public enum DakenType
{
    Normal,    // 経過時間・自分のコンボに応じて自然出題
    EnemySent, // 被弾により自分のキューへ追加
    Trap,      // トラップダケン（煽り長文ペナルティ）
}

// DakenInstance は1つの出題単位。難易度・制限時間・発行時刻はサーバーが確定する。
public sealed class DakenInstance
{
    [JsonPropertyName("dakenId")] public string DakenId { get; set; } = "";
    [JsonPropertyName("type")] public DakenType Type { get; set; }
    [JsonPropertyName("text")] public string Text { get; set; } = "";
    [JsonPropertyName("difficultyLevel")] public int DifficultyLevel { get; set; }
    [JsonPropertyName("timeLimitMs")] public int TimeLimitMs { get; set; }
    // サーバー基準の発行時刻（試合開始起点の単調ms）。Go は int64。
    [JsonPropertyName("issuedAtServerTimeMs")] public long IssuedAtServerTimeMs { get; set; }
}

// PlayerSummary は99人ミニ盤面等に使う他プレイヤーの簡易状態。
public sealed class PlayerSummary
{
    [JsonPropertyName("playerId")] public string PlayerId { get; set; } = "";
    [JsonPropertyName("displayName")] public string DisplayName { get; set; } = "";
    [JsonPropertyName("comboValue")] public int ComboValue { get; set; }
    [JsonPropertyName("dakenStackCount")] public int DakenStackCount { get; set; }
    [JsonPropertyName("dakenStackLimit")] public int DakenStackLimit { get; set; }
    [JsonPropertyName("badgeCount")] public int BadgeCount { get; set; }
    [JsonPropertyName("alive")] public bool Alive { get; set; }
}

// GameParameters の唯一の on-wire 契約（公開サブセット）。
// フルスキーマ（威力係数など内部通貨）はサーバー内部にのみ持つ（AGENTS §4）。
public sealed class GameParametersPublicSubset
{
    [JsonPropertyName("stackLimit")] public int StackLimit { get; set; }
    [JsonPropertyName("trapTriggerInterval")] public int TrapTriggerInterval { get; set; }
    [JsonPropertyName("personalDifficultyStep")] public int PersonalDifficultyStep { get; set; }
    [JsonPropertyName("difficultyMaxLevel")] public int DifficultyMaxLevel { get; set; }
}

// ── メッセージ封筒 ────────────────────────────────────────
// WS 上は { "type": "<MessageName>", "payload": {...} } で送受信する。

public sealed class Envelope
{
    [JsonPropertyName("type")] public string Type { get; set; } = "";
    [JsonPropertyName("payload")] public System.Text.Json.JsonElement Payload { get; set; }
}

// メッセージ種別タグ（Envelope.Type に入る値）。
public static class MessageType
{
    // C2S
    public const string DakenClearReport = "DakenClearReport";
    public const string AttackRequest = "AttackRequest";
    public const string StrategySelect = "StrategySelect";
    public const string MatchmakingJoin = "MatchmakingJoin";
    public const string MatchmakingLeave = "MatchmakingLeave";

    // S2C
    public const string Welcome = "Welcome";
    public const string MatchStart = "MatchStart";
    public const string DakenIssued = "DakenIssued";
    public const string DakenExpired = "DakenExpired";
    public const string ComboUpdated = "ComboUpdated";
    public const string DifficultyUpdated = "DifficultyUpdated";
    public const string AttackIncoming = "AttackIncoming";
    public const string AttackFailed = "AttackFailed";
    public const string OffsetResolved = "OffsetResolved";
    public const string DakenStackUpdated = "DakenStackUpdated";
    public const string KoNotified = "KoNotified";
    public const string PlayerListUpdated = "PlayerListUpdated";
    public const string PlayerListDelta = "PlayerListDelta";
    public const string GameOver = "GameOver";
    public const string MatchmakingStatus = "MatchmakingStatus";
}

// ── C2S メッセージ ───────────────────────────────────────
// 送らないもの：ダケン時間切れ報告・脱落報告（サーバー自律確定。0章3-4）。

// 正典は MissCount。IsMiss は MissCount>0 の冗長フィールド（将来削除候補）。
public sealed class DakenClearReport
{
    [JsonPropertyName("dakenId")] public string DakenId { get; set; } = "";
    [JsonPropertyName("isMiss")] public bool IsMiss { get; set; }
    [JsonPropertyName("missCount")] public int MissCount { get; set; }
    [JsonPropertyName("elapsedMs")] public int ElapsedMs { get; set; }
}

// ConsumedCombo は将来の部分消費UI用。現状サーバーは無視し全消費（Enter=全消費）。
public sealed class AttackRequest
{
    [JsonPropertyName("consumedCombo")] public int ConsumedCombo { get; set; }
}

// StrategyId は 0-9。未選択時の既定は 4（ランダム）。
public sealed class StrategySelect
{
    [JsonPropertyName("strategyId")] public int StrategyId { get; set; }
}

public sealed class MatchmakingJoin { }

public sealed class MatchmakingLeave { }

// ── S2C メッセージ ───────────────────────────────────────

// 接続確立直後に本人へ1回。MatchStart より前に自分のIDを確定させる。
public sealed class Welcome
{
    [JsonPropertyName("playerId")] public string PlayerId { get; set; } = "";
}

public sealed class MatchStart
{
    [JsonPropertyName("matchId")] public string MatchId { get; set; } = "";
    [JsonPropertyName("selfPlayerId")] public string SelfPlayerId { get; set; } = "";
    [JsonPropertyName("players")] public List<PlayerSummary> Players { get; set; } = new();
    [JsonPropertyName("initialDaken")] public DakenInstance InitialDaken { get; set; } = new();
    [JsonPropertyName("parameters")] public GameParametersPublicSubset Parameters { get; set; } = new();
}

// 1回の被弾で複数ダケンを一括送出するため配列。
public sealed class DakenIssued
{
    [JsonPropertyName("daken")] public List<DakenInstance> Daken { get; set; } = new();
}

public sealed class DakenExpired
{
    [JsonPropertyName("dakenId")] public string DakenId { get; set; } = "";
}

[JsonConverter(typeof(JsonStringEnumConverter))]
public enum ComboReason
{
    Clear,    // ノーミスクリアによる加算
    Miss,     // ミスタイプによる減衰
    Consumed, // 攻撃発動による消費
}

public sealed class ComboUpdated
{
    [JsonPropertyName("comboValue")] public int ComboValue { get; set; }
    [JsonPropertyName("delta")] public int Delta { get; set; }
    [JsonPropertyName("reason")] public ComboReason Reason { get; set; }
}

public sealed class DifficultyUpdated
{
    [JsonPropertyName("globalLevel")] public int GlobalLevel { get; set; }
    [JsonPropertyName("personalLevel")] public int PersonalLevel { get; set; }
    // min(global+personal, maxLevel)
    [JsonPropertyName("effectiveLevel")] public int EffectiveLevel { get; set; }
}

// Power は威力単位（内部通貨）。着弾ダケン個数への変換は着弾時。
public sealed class AttackIncoming
{
    [JsonPropertyName("warningId")] public string WarningId { get; set; } = "";
    [JsonPropertyName("attackerId")] public string AttackerId { get; set; } = "";
    [JsonPropertyName("power")] public int Power { get; set; }
    [JsonPropertyName("graceMs")] public int GraceMs { get; set; }
}

[JsonConverter(typeof(JsonStringEnumConverter))]
public enum AttackFailReason
{
    NoTarget, // 対象不成立（生存者が自分だけ等）
    NoCombo,  // コンボ0で発動
}

// コンボは消費されない旨のフィードバック。
public sealed class AttackFailed
{
    [JsonPropertyName("reason")] public AttackFailReason Reason { get; set; }
}

// OffsetAmount は威力単位、RemainderDakenCount は変換後の着弾個数。
// 撃ち返しが成立した場合のみ CounterAttackWarningId で新規予告を紐付ける（不成立なら省略）。
public sealed class OffsetResolved
{
    [JsonPropertyName("warningId")] public string WarningId { get; set; } = "";
    [JsonPropertyName("offsetAmount")] public int OffsetAmount { get; set; }
    [JsonPropertyName("remainderDakenCount")] public int RemainderDakenCount { get; set; }

    [JsonPropertyName("counterAttackWarningId")]
    [JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingNull)]
    public string? CounterAttackWarningId { get; set; }
}

public sealed class DakenStackUpdated
{
    [JsonPropertyName("count")] public int Count { get; set; }
    [JsonPropertyName("limit")] public int Limit { get; set; }
    // トラップ誘発待ちの有無
    [JsonPropertyName("trapPending")] public bool TrapPending { get; set; }
}

// AttackerId が null の脱落は自滅（KO実行者なし）。その場合 BadgesTransferred=0。
// null は明示送出する（キー省略ではない）ため WhenWritingNull は付けない。
public sealed class KoNotified
{
    [JsonPropertyName("attackerId")] public string? AttackerId { get; set; }
    [JsonPropertyName("victimId")] public string VictimId { get; set; } = "";
    [JsonPropertyName("badgesTransferred")] public int BadgesTransferred { get; set; }
}

// フルスナップ。帯域が重い（O(N^2)）ため低頻度スナップ用。高頻度更新は PlayerListDelta（3.1）。
public sealed class PlayerListUpdated
{
    [JsonPropertyName("players")] public List<PlayerSummary> Players { get; set; } = new();
    [JsonPropertyName("aliveCount")] public int AliveCount { get; set; }
}

// 前回から変化したフィールドのみ。null は変化なし。
// DisplayName は MatchStart で初回配布済みのため差分には含めない。
public sealed class PlayerDelta
{
    [JsonPropertyName("playerId")] public string PlayerId { get; set; } = "";

    // count/limit の量子化段階
    [JsonPropertyName("stackRatio")]
    [JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingNull)]
    public int? StackRatio { get; set; }

    [JsonPropertyName("badgeCount")]
    [JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingNull)]
    public int? BadgeCount { get; set; }

    [JsonPropertyName("alive")]
    [JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingNull)]
    public bool? Alive { get; set; }
}

// 帯域対策版。変化プレイヤーのみを送る（3.1）。
public sealed class PlayerListDelta
{
    [JsonPropertyName("changed")] public List<PlayerDelta> Changed { get; set; } = new();
    [JsonPropertyName("aliveCount")] public int AliveCount { get; set; }
}

public sealed class TypingStats
{
    [JsonPropertyName("totalDakenCleared")] public int TotalDakenCleared { get; set; }
    [JsonPropertyName("totalMiss")] public int TotalMiss { get; set; }
    [JsonPropertyName("maxCombo")] public int MaxCombo { get; set; }
    [JsonPropertyName("elapsedMs")] public int ElapsedMs { get; set; }
}

// Rank==1 で優勝、それ以外は脱落。自分の脱落時にも配信される。
public sealed class GameOver
{
    [JsonPropertyName("rank")] public int Rank { get; set; }
    [JsonPropertyName("koCount")] public int KoCount { get; set; }
    [JsonPropertyName("finalBadgeCount")] public int FinalBadgeCount { get; set; }
    [JsonPropertyName("typingStats")] public TypingStats TypingStats { get; set; } = new();
}

// CountdownMs はカウントダウン中のみ（Waiting 中は省略）。
public sealed class MatchmakingStatus
{
    [JsonPropertyName("waitingCount")] public int WaitingCount { get; set; }
    [JsonPropertyName("minPlayers")] public int MinPlayers { get; set; }

    [JsonPropertyName("countdownMs")]
    [JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingNull)]
    public int? CountdownMs { get; set; }
}
