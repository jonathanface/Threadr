import { act, renderHook, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, Mock, vi } from "vitest";

import { api } from "../../../../api";
import { AlertToastType } from "../../../../types/AlertToasts";
import type { SimplifiedAssociation } from "../../../../types/Associations";
import { useSaveAssociations } from "../useSaveAssociations";

vi.mock("../../../../api");

const mockShowLoader = vi.fn();
const mockHideLoader = vi.fn();
vi.mock("../../../../hooks/useLoader", () => ({
  useLoader: () => ({
    showLoader: mockShowLoader,
    hideLoader: mockHideLoader,
  }),
}));

const mockSetAlertState = vi.fn();
vi.mock("../../../../hooks/useToaster", () => ({
  useToaster: () => ({
    setAlertState: mockSetAlertState,
  }),
}));

const assocs: SimplifiedAssociation[] = [
  { association_id: "a1", association_name: "Alice" } as SimplifiedAssociation,
];

describe("useSaveAssociations", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("posts to the associations endpoint and returns data on success", async () => {
    const payload = [{ association_id: "a1", association_name: "Alice" }];
    (api.post as Mock).mockResolvedValue({ data: payload });

    const { result } = renderHook(() => useSaveAssociations("story-1"));

    let returned: unknown;
    await act(async () => {
      returned = await result.current(assocs);
    });

    expect(api.post).toHaveBeenCalledWith(
      "/stories/story-1/associations",
      assocs,
      { headers: { "Content-Type": "application/json" } },
    );
    expect(returned).toEqual(payload);
    expect(mockShowLoader).toHaveBeenCalledTimes(1);
    expect(mockHideLoader).toHaveBeenCalledTimes(1);
    expect(mockSetAlertState).not.toHaveBeenCalled();
  });

  it("fires an error toast when the API call fails", async () => {
    (api.post as Mock).mockRejectedValue(new Error("network down"));

    const { result } = renderHook(() => useSaveAssociations("story-1"));

    await act(async () => {
      await result.current(assocs);
    });

    await waitFor(() => {
      expect(mockSetAlertState).toHaveBeenCalledTimes(1);
    });
    expect(mockSetAlertState).toHaveBeenCalledWith(
      expect.objectContaining({
        title: "Error saving association",
        severity: AlertToastType.error,
        open: true,
      }),
    );
    expect(mockHideLoader).toHaveBeenCalledTimes(1);
  });

  it("is a no-op when storyId is undefined", async () => {
    const { result } = renderHook(() => useSaveAssociations(undefined));

    let returned: unknown = "sentinel";
    await act(async () => {
      returned = await result.current(assocs);
    });

    expect(returned).toBeUndefined();
    expect(api.post).not.toHaveBeenCalled();
    expect(mockShowLoader).not.toHaveBeenCalled();
    expect(mockHideLoader).not.toHaveBeenCalled();
    expect(mockSetAlertState).not.toHaveBeenCalled();
  });
});
