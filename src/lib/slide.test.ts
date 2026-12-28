import { describe, expect, it } from "vitest";
import { splitTitle, wrappedIndex } from "./slide";

describe("wrappedIndex", () => {
  it("wraps forward past the end", () => {
    expect(wrappedIndex(5, 5)).toBe(0);
    expect(wrappedIndex(7, 5)).toBe(2);
  });

  it("wraps backward below zero", () => {
    expect(wrappedIndex(-1, 5)).toBe(4);
    expect(wrappedIndex(-6, 5)).toBe(4);
  });

  it("keeps valid indexes unchanged", () => {
    for (let i = 0; i < 5; i++) expect(wrappedIndex(i, 5)).toBe(i);
  });

  it("returns 0 for an empty collection", () => {
    expect(wrappedIndex(3, 0)).toBe(0);
  });
});

describe("splitTitle", () => {
  it("leaves short titles untouched", () => {
    expect(splitTitle("AI")).toBe("AI");
  });

  it("splits longer titles in the middle", () => {
    expect(splitTitle("智慧城市")).toBe("智慧<br>城市");
    expect(splitTitle("数字经济平台")).toBe("数字经<br>济平台");
  });
});
