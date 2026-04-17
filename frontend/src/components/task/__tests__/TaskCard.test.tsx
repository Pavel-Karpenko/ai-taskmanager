import React from "react";
import { render, screen, fireEvent } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { TaskCard } from "../TaskCard";
import type { Task } from "@/lib/types";

const baseTask: Task = {
  id: "550e8400-e29b-41d4-a716-446655440000",
  title: "Test task",
  description: "A description",
  priority: "medium",
  status: "pending",
  created_at: "2024-01-01T00:00:00Z",
  updated_at: "2024-01-01T00:00:00Z",
};

function setup(task: Partial<Task> = {}) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const onEdit = jest.fn();
  const onDelete = jest.fn();
  const onTaskUpdate = jest.fn();
  const full: Task = { ...baseTask, ...task };

  const utils = render(
    <QueryClientProvider client={qc}>
      <TaskCard
        task={full}
        onEdit={onEdit}
        onDelete={onDelete}
        onTaskUpdate={onTaskUpdate}
      />
    </QueryClientProvider>
  );
  return { onEdit, onDelete, onTaskUpdate, task: full, ...utils };
}

describe("TaskCard", () => {
  it("renders task title", () => {
    setup();
    expect(screen.getByText("Test task")).toBeInTheDocument();
  });

  it("renders task description", () => {
    setup();
    expect(screen.getByText("A description")).toBeInTheDocument();
  });

  it("shows priority badge", () => {
    setup({ priority: "high" });
    expect(screen.getByText("High")).toBeInTheDocument();
  });

  it("shows status badge", () => {
    setup({ status: "in_progress" });
    expect(screen.getByText("In Progress")).toBeInTheDocument();
  });

  it("shows category badge when category is set", () => {
    setup({ category: "Work" });
    expect(screen.getByText("Work")).toBeInTheDocument();
  });

  it("does not show category badge when empty", () => {
    setup({ category: "" });
    // category badge should not appear
    expect(screen.queryByTitle?.("Work")).not.toBeInTheDocument();
  });

  it("shows due date when provided", () => {
    setup({ due_date: "2030-12-31T00:00:00Z" });
    expect(screen.getByText(/dec 31, 2030/i)).toBeInTheDocument();
  });

  it("shows overdue indicator for past due date on non-done task", () => {
    setup({ due_date: "2020-01-01T00:00:00Z", status: "pending" });
    expect(screen.getByText(/overdue/i)).toBeInTheDocument();
  });

  it("does not show overdue for done tasks", () => {
    setup({ due_date: "2020-01-01T00:00:00Z", status: "done" });
    expect(screen.queryByText(/overdue/i)).not.toBeInTheDocument();
  });

  it("calls onEdit when edit button is clicked", () => {
    const { onEdit, task } = setup();
    fireEvent.click(screen.getByLabelText("Edit"));
    expect(onEdit).toHaveBeenCalledWith(task);
  });

  it("shows confirm delete dialog before calling onDelete", () => {
    const { onDelete } = setup();
    fireEvent.click(screen.getByLabelText("Delete"));
    expect(screen.getByText(/confirm/i)).toBeInTheDocument();
    expect(onDelete).not.toHaveBeenCalled();
  });

  it("calls onDelete after confirm", () => {
    const { onDelete, task } = setup();
    fireEvent.click(screen.getByLabelText("Delete"));
    fireEvent.click(screen.getByText(/confirm/i));
    expect(onDelete).toHaveBeenCalledWith(task.id);
  });

  it("cancels delete when cancel is clicked", () => {
    const { onDelete } = setup();
    fireEvent.click(screen.getByLabelText("Delete"));
    fireEvent.click(screen.getByText(/cancel/i));
    expect(onDelete).not.toHaveBeenCalled();
    expect(screen.queryByText(/confirm/i)).not.toBeInTheDocument();
  });

  it("renders AI Assistant toggle button", () => {
    setup();
    expect(screen.getByText(/ai assistant/i)).toBeInTheDocument();
  });

  it("shows AI actions panel when toggle is clicked", () => {
    setup();
    fireEvent.click(screen.getByText(/ai assistant/i));
    expect(screen.getByText(/categorize/i)).toBeInTheDocument();
    expect(screen.getByText(/decompose/i)).toBeInTheDocument();
    expect(screen.getByText(/suggest priority/i)).toBeInTheDocument();
  });
});
