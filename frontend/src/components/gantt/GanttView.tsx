"use client";

import { useQuery } from "@tanstack/react-query";
import { ArrowLeft, Loader2, AlertCircle } from "lucide-react";
import Link from "next/link";
import type { Task } from "@/lib/types";
import { api } from "@/lib/api";
import { useAuth } from "@/providers/AuthProvider";

const PRIORITY_COLOR: Record<string, string> = {
  low: "#4ade80",
  medium: "#facc15",
  high: "#f87171",
};

const GROUP_ORDER: Task["status"][] = ["pending", "in_progress", "done"];
const GROUP_LABEL: Record<string, string> = {
  pending: "Pending",
  in_progress: "In Progress",
  done: "Done",
};

const ROW_H = 44;
const HEADER_H = 52;
const LEFT_W = 260;

function startOf(d: Date) {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate());
}

function addDays(d: Date, n: number) {
  const r = new Date(d);
  r.setDate(r.getDate() + n);
  return r;
}

export function GanttView() {
  const { user } = useAuth();
  const { data, isLoading, isError, error } = useQuery({
    queryKey: ["tasks", {}, user?.id],
    queryFn: () => api.tasks.list({}),
  });

  const tasks = data?.tasks ?? [];
  const today = startOf(new Date());

  // Group by status
  const groups = GROUP_ORDER.map((status) => ({
    status,
    tasks: tasks.filter((t) => t.status === status),
  })).filter((g) => g.tasks.length > 0);

  // Timeline bounds
  const allStarts = tasks.map((t) => startOf(new Date(t.created_at)));
  const allEnds = tasks.map((t) =>
    t.due_date ? startOf(new Date(t.due_date)) : today
  );

  const minDate =
    allStarts.length > 0
      ? addDays(new Date(Math.min(...allStarts.map((d) => d.getTime()))), -3)
      : addDays(today, -7);

  const maxDate =
    allEnds.length > 0
      ? addDays(new Date(Math.max(today.getTime(), ...allEnds.map((d) => d.getTime()))), 10)
      : addDays(today, 14);

  const totalMs = maxDate.getTime() - minDate.getTime();
  const pct = (d: Date) => ((d.getTime() - minDate.getTime()) / totalMs) * 100;

  // Month labels
  const months: { label: string; left: number; width: number }[] = [];
  const cur = new Date(minDate.getFullYear(), minDate.getMonth(), 1);
  while (cur <= maxDate) {
    const mStart = new Date(Math.max(cur.getTime(), minDate.getTime()));
    const mEnd = new Date(cur.getFullYear(), cur.getMonth() + 1, 0); // last day
    const mEndClamped = new Date(Math.min(mEnd.getTime(), maxDate.getTime()));
    const left = pct(mStart);
    const width = pct(mEndClamped) - left;
    if (width > 0) {
      months.push({
        label: cur.toLocaleString("en", { month: "short", year: "numeric" }),
        left,
        width,
      });
    }
    cur.setMonth(cur.getMonth() + 1);
  }

  // Week ticks
  const ticks: { left: number; label: string }[] = [];
  const tick = new Date(minDate);
  while (tick <= maxDate) {
    ticks.push({
      left: pct(tick),
      label: String(tick.getDate()),
    });
    tick.setDate(tick.getDate() + 7);
  }

  const todayPct = pct(today);

  const totalRows = tasks.length + groups.length; // task rows + group header rows
  const timelineH = HEADER_H + totalRows * ROW_H;

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Page header */}
      <header className="bg-white border-b border-gray-200 px-4 py-4 sticky top-0 z-20">
        <div className="max-w-full mx-auto flex items-center gap-3">
          <Link href="/" className="btn-ghost p-1.5">
            <ArrowLeft className="w-4 h-4" />
          </Link>
          <div>
            <h1 className="text-xl font-bold text-gray-900">Gantt Chart</h1>
            <p className="text-xs text-gray-500 mt-0.5">{tasks.length} tasks</p>
          </div>
        </div>
      </header>

      <main className="p-4">
        {isLoading ? (
          <div className="flex justify-center py-20 text-gray-400">
            <Loader2 className="w-6 h-6 animate-spin" />
          </div>
        ) : isError ? (
          <div className="flex flex-col items-center gap-2 py-20 text-red-500">
            <AlertCircle className="w-6 h-6" />
            <p className="text-sm">{(error as Error).message}</p>
          </div>
        ) : tasks.length === 0 ? (
          <div className="text-center py-20 text-gray-400 text-sm">
            No tasks yet. <Link href="/" className="text-indigo-500 underline">Create one</Link>.
          </div>
        ) : (
          <div className="rounded-xl border border-gray-200 bg-white shadow-sm overflow-hidden">
            <div className="flex" style={{ height: timelineH }}>

              {/* ── Left column ── */}
              <div
                className="shrink-0 border-r border-gray-200 flex flex-col"
                style={{ width: LEFT_W }}
              >
                {/* Header spacer */}
                <div
                  className="shrink-0 border-b border-gray-200 bg-gray-50 flex items-end px-3 pb-1"
                  style={{ height: HEADER_H }}
                >
                  <span className="text-xs font-semibold text-gray-500 uppercase tracking-wide">
                    Task
                  </span>
                </div>

                {/* Rows */}
                {groups.map(({ status, tasks: gTasks }) => (
                  <div key={status} className="flex flex-col">
                    {/* Group header */}
                    <div
                      className="flex items-center gap-2 px-3 bg-gray-50 border-b border-gray-200"
                      style={{ height: ROW_H }}
                    >
                      <span className={`badge badge-${status} text-xs`}>
                        {GROUP_LABEL[status]}
                      </span>
                      <span className="text-xs text-gray-400">{gTasks.length}</span>
                    </div>
                    {/* Task names */}
                    {gTasks.map((task) => (
                      <div
                        key={task.id}
                        className="flex items-center px-3 border-b border-gray-100 last:border-0"
                        style={{ height: ROW_H }}
                        title={task.title}
                      >
                        <span className="text-sm text-gray-800 truncate">{task.title}</span>
                      </div>
                    ))}
                  </div>
                ))}
              </div>

              {/* ── Right timeline ── */}
              <div className="flex-1 overflow-x-auto">
                <div style={{ minWidth: 700, height: "100%", position: "relative" }}>

                  {/* Timeline header */}
                  <div
                    className="sticky top-0 z-10 border-b border-gray-200 bg-gray-50"
                    style={{ height: HEADER_H, position: "relative" }}
                  >
                    {/* Month labels */}
                    {months.map((m, i) => (
                      <div
                        key={i}
                        className="absolute top-0 flex items-center px-2 border-r border-gray-200"
                        style={{ left: `${m.left}%`, width: `${m.width}%`, height: HEADER_H / 2 }}
                      >
                        <span className="text-xs font-medium text-gray-600 truncate">
                          {m.label}
                        </span>
                      </div>
                    ))}
                    {/* Day ticks */}
                    {ticks.map((t, i) => (
                      <div
                        key={i}
                        className="absolute flex flex-col items-center"
                        style={{ left: `${t.left}%`, top: HEADER_H / 2 }}
                      >
                        <div className="w-px bg-gray-300" style={{ height: HEADER_H / 2 - 6 }} />
                        <span className="text-[10px] text-gray-400">{t.label}</span>
                      </div>
                    ))}
                  </div>

                  {/* Task rows */}
                  <div style={{ position: "relative" }}>
                    {/* Today line — spans all rows */}
                    <div
                      className="absolute top-0 bottom-0 z-10 pointer-events-none"
                      style={{ left: `${todayPct}%`, width: 2, background: "#ef4444", opacity: 0.7 }}
                    />

                    {groups.map(({ status, tasks: gTasks }) => (
                      <div key={status}>
                        {/* Group header row (empty on right side, just height) */}
                        <div
                          className="border-b border-gray-200 bg-gray-50"
                          style={{ height: ROW_H }}
                        />
                        {gTasks.map((task) => {
                          const start = startOf(new Date(task.created_at));
                          const end = task.due_date
                            ? startOf(new Date(task.due_date))
                            : today;
                          const leftPct = pct(start);
                          const widthPct = Math.max(pct(end) - leftPct, 0.5);
                          const hasDue = Boolean(task.due_date);
                          const isDone = task.status === "done";

                          return (
                            <div
                              key={task.id}
                              className="relative border-b border-gray-100"
                              style={{ height: ROW_H }}
                            >
                              <div
                                className="absolute top-1/2 -translate-y-1/2 rounded flex items-center px-2 overflow-hidden"
                                style={{
                                  left: `${leftPct}%`,
                                  width: `${widthPct}%`,
                                  height: 26,
                                  background: PRIORITY_COLOR[task.priority],
                                  opacity: isDone ? 0.45 : 0.85,
                                  border: hasDue ? "none" : "2px dashed rgba(0,0,0,0.25)",
                                }}
                                title={`${task.title} | ${task.priority} priority${task.due_date ? ` | due ${new Date(task.due_date).toLocaleDateString()}` : " | no due date"}`}
                              >
                                {widthPct > 4 && (
                                  <span className="text-[11px] font-medium text-gray-800 truncate leading-none">
                                    {hasDue
                                      ? new Date(task.due_date!).toLocaleDateString("en", {
                                          month: "short",
                                          day: "numeric",
                                        })
                                      : "no date"}
                                  </span>
                                )}
                              </div>
                            </div>
                          );
                        })}
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            </div>

            {/* Legend */}
            <div className="px-4 py-2.5 border-t border-gray-100 bg-gray-50 flex flex-wrap gap-4 text-xs text-gray-600">
              <span className="font-medium">Priority:</span>
              {(["low", "medium", "high"] as const).map((p) => (
                <span key={p} className="flex items-center gap-1">
                  <span
                    className="w-3 h-3 rounded"
                    style={{ background: PRIORITY_COLOR[p] }}
                  />
                  {p.charAt(0).toUpperCase() + p.slice(1)}
                </span>
              ))}
              <span className="flex items-center gap-1 ml-2">
                <span className="w-3 h-0.5 bg-red-400 inline-block" />
                Today
              </span>
              <span className="flex items-center gap-1">
                <span className="w-5 h-3 rounded border-2 border-dashed border-gray-400 inline-block" />
                No due date
              </span>
            </div>
          </div>
        )}
      </main>
    </div>
  );
}
