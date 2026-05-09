import request, { BASE_API } from "./request";

export interface DailyQuote {
  quote: string;
  author: string;
  category: string;
}

export const getDailyQuoteAPI = () => {
  return request<DailyQuote>({
    url: `${BASE_API}/daily/quote`,
    method: "get",
  }) as unknown as Promise<DailyQuote>;
};
