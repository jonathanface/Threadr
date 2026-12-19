import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { PortraitLightbox } from "../index";

describe("PortraitLightbox", () => {
  it("renders nothing when imageURL is null, even if open", () => {
    const { container } = render(
      <PortraitLightbox open imageURL={null} onClose={vi.fn()} />,
    );
    expect(container.querySelector("img")).toBeNull();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("does not render dialog content when open is false", () => {
    render(
      <PortraitLightbox
        open={false}
        imageURL="https://example.com/portrait.jpg"
        onClose={vi.fn()}
      />,
    );
    expect(screen.queryByRole("img")).toBeNull();
  });

  it("renders the image with the given src and alt when open", () => {
    render(
      <PortraitLightbox
        open
        imageURL="https://example.com/portrait.jpg"
        alt="Alice"
        onClose={vi.fn()}
      />,
    );
    const img = screen.getByRole("img", { name: /alice/i }) as HTMLImageElement;
    expect(img).toBeDefined();
    expect(img.getAttribute("src")).toBe("https://example.com/portrait.jpg");
  });

  it("invokes onClose when the close button is clicked", async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    render(
      <PortraitLightbox
        open
        imageURL="https://example.com/portrait.jpg"
        onClose={onClose}
      />,
    );
    await user.click(
      screen.getByRole("button", { name: /close full-size image/i }),
    );
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("does not invoke onClose when the image itself is clicked", async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    render(
      <PortraitLightbox
        open
        imageURL="https://example.com/portrait.jpg"
        alt="Alice"
        onClose={onClose}
      />,
    );
    await user.click(screen.getByRole("img", { name: /alice/i }));
    expect(onClose).not.toHaveBeenCalled();
  });
});
