import request, { BASE_API } from "./request";
import type { OverviewResult } from "@/types/overview";

export const getOverviewAPI = () => {
  return request<OverviewResult>({
    url: `${BASE_API}/overview`,
    method: "get",
  }) as unknown as Promise<OverviewResult>;
};
