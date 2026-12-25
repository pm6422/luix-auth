import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { InlineLoading, Input, PageHeader, cn } from "@luixtech/ui";
import { dashboardApi, type DailyActivePoint } from "../api";

function formatDelta(delta: number) {
  if (delta > 0) return `(+${delta})`;
  return `(${delta})`;
}

function deltaClass(delta: number) {
  if (delta > 0) return "text-emerald-600 dark:text-emerald-400";
  if (delta < 0) return "text-rose-600 dark:text-rose-400";
  return "text-muted-foreground";
}

function todayUTC(): string {
  return new Date().toISOString().slice(0, 10);
}

function DAUChart({ series }: { series: DailyActivePoint[] }) {
  const [hoveredIdx, setHoveredIdx] = useState<number | null>(null);

  const chart = useMemo(() => {
    const width = 760;
    const height = 220;
    const padLeft = 36;
    const padRight = 16;
    const padTop = 18;
    const padBottom = 30;
    const innerW = width - padLeft - padRight;
    const innerH = height - padTop - padBottom;

    const maxVal = Math.max(2, ...series.map((p) => p.count));
    const niceMax = Math.ceil(maxVal / 2) * 2;
    const stepX = series.length > 1 ? innerW / (series.length - 1) : innerW;

    const points = series.map((p, i) => ({
      ...p,
      x: padLeft + i * stepX,
      y: padTop + innerH - (p.count / niceMax) * innerH,
    }));

    const linePath = points
      .map((p, i) => `${i === 0 ? "M" : "L"} ${p.x.toFixed(1)} ${p.y.toFixed(1)}`)
      .join(" ");

    const areaPath =
      points.length > 0
        ? `${linePath} L ${points[points.length - 1].x.toFixed(1)} ${(padTop + innerH).toFixed(1)} L ${points[0].x.toFixed(1)} ${(padTop + innerH).toFixed(1)} Z`
        : "";

    const yTicks = [0, niceMax / 2, niceMax];

    return { width, height, padLeft, padTop, innerW, innerH, points, linePath, areaPath, yTicks };
  }, [series]);

  if (series.length === 0) {
    return (
      <div className="h-52 flex items-center justify-center text-xs text-muted-foreground">
        暂无趋势数据
      </div>
    );
  }

  const activePoint =
    hoveredIdx !== null && chart.points[hoveredIdx]
      ? chart.points[hoveredIdx]
      : null;

  return (
    <div className="relative w-full overflow-x-auto">
      <svg
        viewBox={`0 0 ${chart.width} ${chart.height}`}
        className="w-full h-56 text-foreground"
        role="img"
        aria-label="日活用户 30 天趋势图"
      >
        {/* Horizontal grid lines and Y axis ticks */}
        {chart.yTicks.map((tick) => {
          const y =
            chart.padTop +
            chart.innerH -
            (tick / Math.max(1, chart.yTicks[chart.yTicks.length - 1])) *
              chart.innerH;
          return (
            <g key={tick}>
              <line
                x1={chart.padLeft}
                y1={y}
                x2={chart.width - 16}
                y2={y}
                className="stroke-border/60"
                strokeDasharray={tick === 0 ? undefined : "3 3"}
                strokeWidth="1"
              />
              <text
                x={chart.padLeft - 8}
                y={y + 3}
                textAnchor="end"
                className="fill-muted-foreground text-[10px] tabular-nums"
              >
                {tick}
              </text>
            </g>
          );
        })}

        {/* Area and trend line */}
        {chart.areaPath && (
          <path d={chart.areaPath} className="fill-foreground/10" />
        )}
        {chart.linePath && (
          <path
            d={chart.linePath}
            fill="none"
            className="stroke-foreground"
            strokeWidth="2"
            strokeLinejoin="round"
            strokeLinecap="round"
          />
        )}

        {/* X axis labels (every 5 days + last day) */}
        {chart.points.map((p, i) => {
          const showLabel =
            i === 0 || i === chart.points.length - 1 || i % 5 === 0;
          if (!showLabel) return null;
          return (
            <text
              key={p.date}
              x={p.x}
              y={chart.height - 8}
              textAnchor="middle"
              className="fill-muted-foreground text-[10px] tabular-nums"
            >
              {p.date.slice(5)}
            </text>
          );
        })}

        {/* Active hover guideline and marker */}
        {activePoint && (
          <g>
            <line
              x1={activePoint.x}
              y1={chart.padTop}
              x2={activePoint.x}
              y2={chart.padTop + chart.innerH}
              className="stroke-foreground/30"
              strokeWidth="1"
              strokeDasharray="3 3"
            />
            <circle
              cx={activePoint.x}
              cy={activePoint.y}
              r="4"
              className="fill-foreground stroke-background"
              strokeWidth="2"
            />
          </g>
        )}

        {/* Transparent hit targets for smooth hover */}
        {chart.points.map((p, i) => {
          const colW =
            chart.points.length > 1
              ? chart.innerW / (chart.points.length - 1)
              : chart.innerW;
          return (
            <rect
              key={`hit-${p.date}`}
              x={p.x - colW / 2}
              y={chart.padTop}
              width={colW}
              height={chart.innerH}
              fill="transparent"
              onMouseEnter={() => setHoveredIdx(i)}
              onMouseLeave={() => setHoveredIdx(null)}
            />
          );
        })}
      </svg>

      {activePoint && (
        <div className="absolute top-2 right-4 rounded-xl border border-border/60 bg-card/95 backdrop-blur-sm px-3 py-1.5 shadow-sm text-xs flex items-center gap-2 pointer-events-none">
          <span className="text-muted-foreground font-mono">
            {activePoint.date}
          </span>
          <span className="font-bold tabular-nums">{activePoint.count} 人</span>
        </div>
      )}
    </div>
  );
}

export function DashboardPage() {
  const [date, setDate] = useState(todayUTC);

  const { data, isLoading } = useQuery({
    queryKey: ["dashboard", date],
    queryFn: () => dashboardApi.getOverview(date),
  });

  return (
    <div className="space-y-5 pb-8">
      <PageHeader
        title="仪表盘"
        description="查看所有应用的用户增长与活跃度概况（按 UTC 日期统计）。"
      />

      {isLoading || !data ? (
        <div className="py-16 flex justify-center">
          <InlineLoading text="正在加载统计数据..." />
        </div>
      ) : (
        <div className="space-y-4">
          {/* Top KPI row */}
          <div className="grid gap-4 sm:grid-cols-3">
            <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-3">
              <div className="text-xs font-medium text-muted-foreground">
                总用户
              </div>
              <div className="text-2xl font-black tracking-tight tabular-nums">
                {data.totalUsers}
              </div>
            </div>

            <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-3">
              <div className="text-xs font-medium text-muted-foreground">
                今日新增
              </div>
              <div className="flex items-baseline justify-between gap-2">
                <span className="text-2xl font-black tracking-tight tabular-nums">
                  {data.newUsersToday}
                </span>
                <span
                  className={cn(
                    "text-xs font-semibold tabular-nums",
                    deltaClass(data.newUsersTodayDelta),
                  )}
                >
                  {formatDelta(data.newUsersTodayDelta)}
                </span>
              </div>
            </div>

            <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-3">
              <div className="text-xs font-medium text-muted-foreground">
                7 日新增
              </div>
              <div className="flex items-baseline justify-between gap-2">
                <span className="text-2xl font-black tracking-tight tabular-nums">
                  {data.newUsersLast7Days}
                </span>
                <span
                  className={cn(
                    "text-xs font-semibold tabular-nums",
                    deltaClass(data.newUsersLast7DaysDelta),
                  )}
                >
                  {formatDelta(data.newUsersLast7DaysDelta)}
                </span>
              </div>
            </div>
          </div>

          {/* Main DAU chart card */}
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="space-y-1">
                <div className="text-xs font-medium text-muted-foreground">
                  日活用户（DAU）
                </div>
                <div className="flex items-baseline gap-2">
                  <span className="text-2xl font-black tracking-tight tabular-nums">
                    {data.dau}
                  </span>
                  <span
                    className={cn(
                      "text-xs font-semibold tabular-nums",
                      deltaClass(data.dauDelta),
                    )}
                  >
                    {formatDelta(data.dauDelta)}
                  </span>
                </div>
              </div>
              <div className="flex items-center gap-2">
                <span className="text-xs text-muted-foreground">截止日期</span>
                <Input
                  type="date"
                  value={date}
                  max={todayUTC()}
                  onChange={(e) => setDate(e.target.value || todayUTC())}
                  className="h-9 w-40 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                />
              </div>
            </div>

            <DAUChart series={data.dauSeries} />

            {/* WAU / MAU row */}
            <div className="grid gap-4 sm:grid-cols-2 pt-2">
              <div className="rounded-xl border border-border/50 bg-muted/20 p-4 space-y-2">
                <div className="text-xs font-medium text-muted-foreground">
                  周活用户（WAU）
                </div>
                <div className="flex items-baseline justify-between gap-2">
                  <span className="text-xl font-black tracking-tight tabular-nums">
                    {data.wau}
                  </span>
                  <span
                    className={cn(
                      "text-xs font-semibold tabular-nums",
                      deltaClass(data.wauDelta),
                    )}
                  >
                    {formatDelta(data.wauDelta)}
                  </span>
                </div>
              </div>

              <div className="rounded-xl border border-border/50 bg-muted/20 p-4 space-y-2">
                <div className="text-xs font-medium text-muted-foreground">
                  月活用户（MAU）
                </div>
                <div className="flex items-baseline justify-between gap-2">
                  <span className="text-xl font-black tracking-tight tabular-nums">
                    {data.mau}
                  </span>
                  <span
                    className={cn(
                      "text-xs font-semibold tabular-nums",
                      deltaClass(data.mauDelta),
                    )}
                  >
                    {formatDelta(data.mauDelta)}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
