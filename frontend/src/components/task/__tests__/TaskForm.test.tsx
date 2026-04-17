import React from "react";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { TaskForm } from "../TaskForm";
import type { Task } from "@/lib/types";

const baseTask: Task = {
  id: "550e8400-e29b-41d4-a716-446655440000",
  title: "Existing task",
  description: "Existing description",
  priority: "high",
  status: "in_progress",
  created_at: "2024-01-01T00:00:00Z",
  updated_at: "2024-01-01T00:00:00Z",
};

function setup(task?: Task) {
  const onSubmit = jest.fn().mockResolvedValue(undefined);
  const onClose = jest.fn();
  render(<TaskForm task={task} onSubmit={onSubmit} onClose={onClose} />);
  return { onSubmit, onClose };
}

describe("TaskForm – create mode", () => {
  it("renders empty form with correct heading", () => {
    setup();
    expect(screen.getByText("New Task")).toBeInTheDocument();
    expect(screen.getByPlaceholderText(/what needs to be done/i)).toHaveValue("");
  });

  it("shows validation error on empty submit", async () => {
    setup();
    fireEvent.click(screen.getByText(/create task/i));
    await waitFor(() =>
      expect(screen.getByText(/title is required/i)).toBeInTheDocument()
    );
  });

  it("calls onSubmit with correct data including category", async () => {
    const { onSubmit } = setup();
    await userEvent.type(screen.getByPlaceholderText(/what needs to be done/i), "Buy milk");
    fireEvent.change(screen.getByDisplayValue("Medium"), { target: { value: "high" } });
    fireEvent.change(screen.getByPlaceholderText(/e\.g\. work/i), { target: { value: "Shopping" } });
    fireEvent.click(screen.getByText(/create task/i));
    await waitFor(() => expect(onSubmit).toHaveBeenCalledTimes(1));
    const args = onSubmit.mock.calls[0][0];
    expect(args.title).toBe("Buy milk");
    expect(args.priority).toBe("high");
    expect(args.category).toBe("Shopping");
  });

  it("calls onClose after successful submit", async () => {
    const { onClose } = setup();
    await userEvent.type(screen.getByPlaceholderText(/what needs to be done/i), "Task");
    fireEvent.click(screen.getByText(/create task/i));
    await waitFor(() => expect(onClose).toHaveBeenCalled());
  });

  it("calls onClose when Cancel is clicked", () => {
    const { onClose } = setup();
    fireEvent.click(screen.getByText("Cancel"));
    expect(onClose).toHaveBeenCalled();
  });

  it("shows error message when onSubmit rejects", async () => {
    const onSubmit = jest.fn().mockRejectedValue(new Error("Server error"));
    const onClose = jest.fn();
    render(<TaskForm onSubmit={onSubmit} onClose={onClose} />);
    await userEvent.type(screen.getByPlaceholderText(/what needs to be done/i), "Task");
    fireEvent.click(screen.getByText(/create task/i));
    await waitFor(() =>
      expect(screen.getByText("Server error")).toBeInTheDocument()
    );
  });
});

describe("TaskForm – edit mode", () => {
  it("renders edit heading", () => {
    setup(baseTask);
    expect(screen.getByText("Edit Task")).toBeInTheDocument();
  });

  it("pre-fills form fields", () => {
    setup(baseTask);
    expect(screen.getByDisplayValue("Existing task")).toBeInTheDocument();
    expect(screen.getByDisplayValue("Existing description")).toBeInTheDocument();
    expect(screen.getByDisplayValue("High")).toBeInTheDocument();
    expect(screen.getByDisplayValue("In Progress")).toBeInTheDocument();
  });

  it("calls onSubmit with updated title", async () => {
    const { onSubmit } = setup(baseTask);
    const titleInput = screen.getByDisplayValue("Existing task");
    await userEvent.clear(titleInput);
    await userEvent.type(titleInput, "Updated task");
    fireEvent.click(screen.getByText(/save changes/i));
    await waitFor(() => expect(onSubmit).toHaveBeenCalled());
    expect(onSubmit.mock.calls[0][0].title).toBe("Updated task");
  });
});
