"use client";

import { Search, X } from "lucide-react";
import type { TaskFilter } from "@/lib/types";

interface Props {
  filter: TaskFilter;
  onChange: (f: TaskFilter) => void;
}

export function TaskFilters({ filter, onChange }: Props) {
  const set = (patch: Partial<TaskFilter>) => onChange({ ...filter, ...patch });
  const clear = () => onChange({});
  const hasFilters =
    filter.status || filter.priority || filter.due_before || filter.q;

  return (
    <div className="flex flex-wrap gap-2 items-center">
      {/* Search */}
      <div className="relative flex-1 min-w-[200px]">
        <Search className="absolute left-2.5 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
        <input
          type="text"
          placeholder="Search tasks…"
          value={filter.q ?? ""}
          onChange={(e) => set({ q: e.target.value })}
          className="input pl-8"
        />
      </div>

      {/* Status */}
      <div className="relative">
        <select
          value={filter.status ?? ""}
          onChange={(e) => set({ status: e.target.value as TaskFilter["status"] })}
          className="select w-36"
        >
          <option value="">All statuses</option>
          <option value="pending">Pending</option>
          <option value="in_progress">In Progress</option>
          <option value="done">Done</option>
        </select>
      </div>

      {/* Priority */}
      <div className="relative">
        <select
          value={filter.priority ?? ""}
          onChange={(e) => set({ priority: e.target.value as TaskFilter["priority"] })}
          className="select w-36"
        >
          <option value="">All priorities</option>
          <option value="low">Low</option>
          <option value="medium">Medium</option>
          <option value="high">High</option>
        </select>
      </div>

      {/* Due before */}
      <input
        type="date"
        value={filter.due_before ?? ""}
        onChange={(e) => set({ due_before: e.target.value || undefined })}
        className="input w-40"
        title="Due before"
      />

      {/* Clear */}
      {hasFilters && (
        <button onClick={clear} className="btn-ghost text-xs gap-1">
          <X className="w-3.5 h-3.5" />
          Clear
        </button>
      )}
    </div>
  );
}
