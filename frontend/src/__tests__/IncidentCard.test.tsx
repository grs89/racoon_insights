import React from "react";
import { render, screen, fireEvent } from "@testing-library/react";
import "@testing-library/jest-dom";
import { IncidentCard } from "@/components/dashboard/IncidentCard";
import type { Incident } from "@/types";

// ─────────────────────────────────────────────────────────────────────────────
// Fixtures
// ─────────────────────────────────────────────────────────────────────────────
const baseIncident: Incident = {
  id: "aws-test-001",
  provider: "aws",
  service: "Amazon EC2",
  region: "us-east-1",
  title: "EC2 connectivity issue in us-east-1",
  description: "Users may experience connectivity issues",
  status: "investigating",
  severity: "warning",
  lat: 37.92,
  lon: -78.02,
  started_at: new Date(Date.now() - 45 * 60 * 1000).toISOString(),
  resolved_at: null,
  source_url: "https://status.aws.amazon.com/",
};

const criticalIncident: Incident = {
  ...baseIncident,
  id: "aws-002",
  severity: "critical",
  status: "investigating",
};

const resolvedIncident: Incident = {
  ...baseIncident,
  id: "aws-003",
  severity: "informational",
  status: "resolved",
  resolved_at: new Date(Date.now() - 10 * 60 * 1000).toISOString(),
};

const githubIncident: Incident = {
  ...baseIncident,
  id: "github-001",
  provider: "github",
  service: "GitHub Actions",
  region: "global",
  source_url: undefined,
};

// ─────────────────────────────────────────────────────────────────────────────
// Rendering
// ─────────────────────────────────────────────────────────────────────────────
describe("IncidentCard", () => {
  it("renders incident title", () => {
    render(<IncidentCard incident={baseIncident} />);
    expect(screen.getByText(/EC2 connectivity issue/i)).toBeInTheDocument();
  });

  it("renders service name", () => {
    render(<IncidentCard incident={baseIncident} />);
    expect(screen.getByText("Amazon EC2")).toBeInTheDocument();
  });

  it("renders region badge", () => {
    render(<IncidentCard incident={baseIncident} />);
    expect(screen.getByText("us-east-1")).toBeInTheDocument();
  });

  it("renders severity", () => {
    render(<IncidentCard incident={baseIncident} />);
    expect(screen.getByText("warning")).toBeInTheDocument();
  });

  it("renders status", () => {
    render(<IncidentCard incident={baseIncident} />);
    expect(screen.getByText("investigating")).toBeInTheDocument();
  });

  it('renders external link when source_url is present', () => {
    render(<IncidentCard incident={baseIncident} />);
    const link = screen.getByTitle("Open official status page");
    expect(link).toBeInTheDocument();
    expect(link).toHaveAttribute("href", baseIncident.source_url);
    expect(link).toHaveAttribute("target", "_blank");
  });

  it("does not render external link when source_url is absent", () => {
    render(<IncidentCard incident={githubIncident} />);
    expect(screen.queryByTitle("Open official status page")).not.toBeInTheDocument();
  });

  it("falls back to provider name when service is empty", () => {
    const noServiceIncident = { ...baseIncident, service: "" };
    render(<IncidentCard incident={noServiceIncident} />);
    expect(screen.getByText("Amazon Web Services")).toBeInTheDocument();
  });

  it('shows "Global" when region is empty', () => {
    const noRegion = { ...baseIncident, region: "" };
    render(<IncidentCard incident={noRegion} />);
    expect(screen.getByText("Global")).toBeInTheDocument();
  });
});

// ─────────────────────────────────────────────────────────────────────────────
// Status states
// ─────────────────────────────────────────────────────────────────────────────
describe("IncidentCard status indicators", () => {
  it("shows resolved status for resolved incidents", () => {
    render(<IncidentCard incident={resolvedIncident} />);
    expect(screen.getByText("resolved")).toBeInTheDocument();
  });

  it("shows investigating status for active incidents", () => {
    render(<IncidentCard incident={baseIncident} />);
    expect(screen.getByText("investigating")).toBeInTheDocument();
  });
});

// ─────────────────────────────────────────────────────────────────────────────
// Click handler
// ─────────────────────────────────────────────────────────────────────────────
describe("IncidentCard click behavior", () => {
  it("calls onClick when card is clicked", () => {
    const handleClick = jest.fn();
    render(<IncidentCard incident={baseIncident} onClick={handleClick} />);
    fireEvent.click(screen.getByText(/EC2 connectivity issue/i));
    expect(handleClick).toHaveBeenCalledTimes(1);
  });

  it("does not throw when onClick is not provided", () => {
    render(<IncidentCard incident={baseIncident} />);
    expect(() => {
      fireEvent.click(screen.getByText(/EC2 connectivity issue/i));
    }).not.toThrow();
  });

  it("external link click does not propagate to card onClick", () => {
    const handleClick = jest.fn();
    render(<IncidentCard incident={baseIncident} onClick={handleClick} />);
    const link = screen.getByTitle("Open official status page");
    fireEvent.click(link);
    // stopPropagation is called, so card onClick should NOT be triggered
    expect(handleClick).not.toHaveBeenCalled();
  });
});

// ─────────────────────────────────────────────────────────────────────────────
// Severity styles
// ─────────────────────────────────────────────────────────────────────────────
describe("IncidentCard severity visual treatment", () => {
  it("renders critical severity text", () => {
    render(<IncidentCard incident={criticalIncident} />);
    expect(screen.getByText("critical")).toBeInTheDocument();
  });

  it("renders informational severity text for resolved", () => {
    render(<IncidentCard incident={resolvedIncident} />);
    expect(screen.getByText("informational")).toBeInTheDocument();
  });
});

// ─────────────────────────────────────────────────────────────────────────────
// Provider colors
// ─────────────────────────────────────────────────────────────────────────────
describe("IncidentCard provider dot", () => {
  it("renders provider indicator with correct title for GitHub", () => {
    render(<IncidentCard incident={githubIncident} />);
    const dot = screen.getByTitle("GitHub");
    expect(dot).toBeInTheDocument();
  });

  it("renders provider indicator for aws", () => {
    render(<IncidentCard incident={baseIncident} />);
    const dot = screen.getByTitle("Amazon Web Services");
    expect(dot).toBeInTheDocument();
  });
});
