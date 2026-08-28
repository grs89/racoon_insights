import React from "react";
import { render, screen, fireEvent } from "@testing-library/react";
import "@testing-library/jest-dom";
import { ThemeProvider, useTheme } from "@/lib/theme-provider";

// ─────────────────────────────────────────────────────────────────────────────
// Helper: consumer component
// ─────────────────────────────────────────────────────────────────────────────
function ThemeDisplay() {
  const { theme, toggleTheme, setTheme } = useTheme();
  return (
    <div>
      <span data-testid="theme">{theme}</span>
      <button data-testid="toggle" onClick={toggleTheme}>
        Toggle
      </button>
      <button data-testid="set-light" onClick={() => setTheme("light")}>
        Set Light
      </button>
      <button data-testid="set-dark" onClick={() => setTheme("dark")}>
        Set Dark
      </button>
    </div>
  );
}

const renderWithProvider = () =>
  render(
    <ThemeProvider>
      <ThemeDisplay />
    </ThemeProvider>
  );

// ─────────────────────────────────────────────────────────────────────────────
// ThemeProvider tests
// ─────────────────────────────────────────────────────────────────────────────
describe("ThemeProvider", () => {
  beforeEach(() => {
    localStorage.clear();
    document.documentElement.className = "";
  });

  it("defaults to dark theme", () => {
    renderWithProvider();
    // Before mount effect, initial state is "dark"
    expect(screen.getByTestId("theme").textContent).toBe("dark");
  });

  it("toggles from dark to light", () => {
    renderWithProvider();
    fireEvent.click(screen.getByTestId("toggle"));
    expect(screen.getByTestId("theme").textContent).toBe("light");
  });

  it("toggles back from light to dark", () => {
    renderWithProvider();
    fireEvent.click(screen.getByTestId("toggle")); // → light
    fireEvent.click(screen.getByTestId("toggle")); // → dark
    expect(screen.getByTestId("theme").textContent).toBe("dark");
  });

  it("setTheme sets to light explicitly", () => {
    renderWithProvider();
    fireEvent.click(screen.getByTestId("set-light"));
    expect(screen.getByTestId("theme").textContent).toBe("light");
    expect(localStorage.getItem("racoon-theme")).toBe("light");
  });

  it("setTheme sets to dark explicitly", () => {
    renderWithProvider();
    fireEvent.click(screen.getByTestId("set-dark"));
    expect(screen.getByTestId("theme").textContent).toBe("dark");
    expect(localStorage.getItem("racoon-theme")).toBe("dark");
  });

  it("persists theme selection in localStorage", () => {
    renderWithProvider();
    fireEvent.click(screen.getByTestId("set-light"));
    expect(localStorage.getItem("racoon-theme")).toBe("light");
    fireEvent.click(screen.getByTestId("set-dark"));
    expect(localStorage.getItem("racoon-theme")).toBe("dark");
  });

  it("adds dark class to documentElement when dark", () => {
    renderWithProvider();
    fireEvent.click(screen.getByTestId("set-dark"));
    expect(document.documentElement.classList.contains("dark")).toBe(true);
  });

  it("removes dark class from documentElement when light", () => {
    document.documentElement.classList.add("dark");
    renderWithProvider();
    fireEvent.click(screen.getByTestId("set-light"));
    expect(document.documentElement.classList.contains("dark")).toBe(false);
  });
});

// ─────────────────────────────────────────────────────────────────────────────
// useTheme default context values
// ─────────────────────────────────────────────────────────────────────────────
describe("useTheme outside provider", () => {
  it("returns default dark context value", () => {
    function Consumer() {
      const { theme } = useTheme();
      return <span data-testid="t">{theme}</span>;
    }
    render(<Consumer />);
    expect(screen.getByTestId("t").textContent).toBe("dark");
  });
});
