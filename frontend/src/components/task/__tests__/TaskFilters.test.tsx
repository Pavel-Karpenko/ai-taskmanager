import React from "react";
import { render, screen, fireEvent } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { TaskFilters } from "../TaskFilters";
import type { TaskFilter } from "@/lib/types";

function setup(filter: TaskFilter = {}) {
  const onChange = jest.fn();
  const utils = render(<TaskFilters filter={filter} onChange={onChange} />);
  return { onChange, ...utils };
}

describe("TaskFilters", () => {
  it("renders search input", () => {
    setup();
    expect(screen.getByPlaceholderText(/search tasks/i)).toBeInTheDocument();
  });

  it("renders status and priority selects", () => {
    setup();
    expect(screen.getByDisplayValue("All statuses")).toBeInTheDocument();
    expect(screen.getByDisplayValue("All priorities")).toBeInTheDocument();
  });

  it("calls onChange when search input changes", () => {
    const { onChange } = setup();
    const input = screen.getByPlaceholderText(/search tasks/i);
    // Use fireEvent.change because the input is controlled; value doesn't
    // accumulate without real state updates.
    fireEvent.change(input, { target: { value: "fix" } });
    expect(onChange).toHaveBeenCalledWith(expect.objectContaining({ q: "fix" }));
  });

  it("calls onChange when status filter changes", () => {
    const { onChange } = setup();
    const select = screen.getByDisplayValue("All statuses");
    fireEvent.change(select, { target: { value: "done" } });
    expect(onChange).toHaveBeenCalledWith(expect.objectContaining({ status: "done" }));
  });

  it("calls onChange when priority filter changes", () => {
    const { onChange } = setup();
    const select = screen.getByDisplayValue("All priorities");
    fireEvent.change(select, { target: { value: "high" } });
    expect(onChange).toHaveBeenCalledWith(expect.objectContaining({ priority: "high" }));
  });

  it("shows clear button when filters are active", () => {
    setup({ status: "pending" });
    expect(screen.getByText(/clear/i)).toBeInTheDocument();
  });

  it("hides clear button when no filters", () => {
    setup({});
    expect(screen.queryByText(/clear/i)).not.toBeInTheDocument();
  });

  it("calls onChange with empty filter when clear is clicked", () => {
    const { onChange } = setup({ status: "pending", q: "test" });
    fireEvent.click(screen.getByText(/clear/i));
    expect(onChange).toHaveBeenCalledWith({});
  });

  it("preserves existing filters when one changes", () => {
    const { onChange } = setup({ priority: "high" });
    const statusSelect = screen.getByDisplayValue("All statuses");
    fireEvent.change(statusSelect, { target: { value: "done" } });
    expect(onChange).toHaveBeenCalledWith(
      expect.objectContaining({ priority: "high", status: "done" })
    );
  });
});
