import { describe, expect, it } from "vitest";
import { firstAnswers, isMirrorComplete, toSave } from "./answers";

describe("first answers", () => {
  it("can be saved as they are", () => {
    const answers = firstAnswers();
    expect(isMirrorComplete(answers.mirror)).toBe(true);
    expect(toSave(answers)).toMatchObject({
      auto: true,
      mirror: true,
      mirrorChannel: "",
      apiId: "",
      group: true,
      directEnabled: false,
      newsEnabled: false,
      indexQualities: [],
      indexSkipCam: false,
    });
  });
});

describe("toSave", () => {
  it("sends only the kind of mirror that was picked", () => {
    const answers = firstAnswers();
    const mirror = { ...answers.mirror, channel: " @films " };
    expect(toSave({ ...answers, mirror: { ...mirror, kind: "existing" } })).toMatchObject({
      mirror: true,
      mirrorTitle: "",
      mirrorUsername: "",
      mirrorChannel: "@films",
    });
    expect(toSave({ ...answers, mirror: { ...mirror, kind: "none" } })).toMatchObject({
      mirror: false,
      mirrorTitle: "",
      mirrorChannel: "",
    });
  });

  it("sends the typed Telegram details of the manual way", () => {
    const manual = { apiId: "1", apiHash: "h", channel: "-1001", bots: "1:a" };
    expect(toSave({ ...firstAnswers(), languages: ["fa", "en"], manual })).toMatchObject({
      auto: false,
      language: "fa,en",
      ...manual,
    });
  });

  it("sends the channel and quality choices from setup", () => {
    const answers = {
      ...firstAnswers(),
      directOn: true,
      directAutoAdd: false,
      directChannels: ["@films"],
      newsOn: true,
      newsAutoAdd: true,
      newsChannels: ["@news"],
      indexQualities: ["1080", "4k"],
      indexSkipCam: true,
    };
    expect(toSave(answers)).toMatchObject({
      directEnabled: true,
      directAutoAdd: false,
      directChannels: ["@films"],
      newsEnabled: true,
      newsAutoAdd: true,
      newsChannels: ["@news"],
      indexQualities: ["1080", "4k"],
      indexSkipCam: true,
    });
  });

  it("asks for no other media server or request app", () => {
    const keys = Object.keys(toSave(firstAnswers())).join().toLowerCase();
    expect(keys).not.toMatch(/jellyfin|seerr/);
  });
});

describe("what is missing", () => {
  it("needs a channel for a mirror that exists, and an allowed name for a new one", () => {
    const { mirror } = firstAnswers();
    expect(isMirrorComplete({ ...mirror, kind: "existing" })).toBe(false);
    expect(isMirrorComplete({ ...mirror, username: "1films" })).toBe(false);
  });
});
