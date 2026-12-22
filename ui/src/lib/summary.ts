import { queryOptions } from "@tanstack/react-query";
import { api } from "./api";

export type Summary = {
  title: string;
  date: string;
  recap: string;
  topics: { title: string; votes: number }[];
  unnamed: number;
  actions: { what: string; who: string; dueOn: string; done: boolean }[];
};

export type RoomSummary = Summary & { retroId: string; shared: boolean };

export const summaryQuery = (retroId: string) =>
  queryOptions({
    queryKey: ["summary", retroId],
    queryFn: () => api<RoomSummary>(`/api/retros/${encodeURIComponent(retroId)}/summary`),
  });

export const sharedSummaryQuery = (token: string) =>
  queryOptions({
    queryKey: ["shared-summary", token],
    queryFn: () => api<Summary>(`/api/summaries/${encodeURIComponent(token)}`),
  });

const link = (retroId: string) => `/api/retros/${encodeURIComponent(retroId)}/summary/link`;

export const shareSummary = (retroId: string) => api<{ path: string }>(link(retroId), { method: "POST" }).then((r) => new URL(r.path, location.origin).href);
export const stopSharing = (retroId: string) => api<void>(link(retroId), { method: "DELETE" });
