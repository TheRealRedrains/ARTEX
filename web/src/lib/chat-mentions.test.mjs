import assert from "node:assert/strict";
import test from "node:test";
import { activeMention, mentionSearch, mentionToken, selectedMentions } from "./chat-mentions.ts";

// Chinese aliases remain supported for users who type in Chinese.
test("mention trigger supports Chinese and cursor placement without hijacking email", () => {
  assert.equal(activeMention("user@example.com", 16), null);
  assert.equal(activeMention("Selected @[finding#1 X]", 23), null);
  assert.deepEqual(activeMention("查看@漏洞 后面的文字", 5), { start: 2, end: 5, query: "漏洞" });
  assert.equal(activeMention("@漏洞\n下一行", 8), null);
});

test("categories, Chinese aliases, IP and keyword search", () => {
  assert.equal(mentionSearch("").categories.length, 9);
  assert.equal(mentionSearch("漏").categories[0].kind, "finding");
  assert.equal(mentionSearch("漏洞").kind, "finding");
  assert.equal(mentionSearch("漏洞SQL注入").query, "SQL注入");
  assert.equal(mentionSearch("ip 192.0.2.1").kind, "ip");
  assert.equal(mentionSearch("接口 GET /api").query, "GET /api");
  assert.equal(mentionSearch("acme.com").kind, "");
});

test("tokens roundtrip labels and removing one reference preserves its neighbors", () => {
  const first = mentionToken({ kind: "finding", id: 12, label: "Title[1]\nDescription" });
  const second = mentionToken({ kind: "ip", id: 13, label: "192.0.2.1" });
  const value = `Analyze ${first} and ${second}`;
  const selected = selectedMentions(value);
  assert.equal(selected.length, 2);
  assert.equal(selected[0].label, "Finding #12 · Title(1) Description");
  const next = value.slice(0, selected[0].start) + value.slice(selected[0].start + selected[0].token.length);
  assert.equal(selectedMentions(next)[0].token, second);
});

// legacy-compat: tokens written with Chinese kind names by older versions.
test("all mention kinds use stable tokens and recognize their legacy Chinese form", () => {
 const kinds = ["finding", "asset", "company", "endpoint", "ip", "app", "root_domain", "subdomain", "service"];
 const legacy = ["漏洞", "资产", "企业", "接口", "IP", "应用", "域名", "子域名", "服务"];
 for (const [i, kind] of kinds.entries()) {
   const token = mentionToken({kind, id:i + 1, label:"Keep user name"});
   assert.ok(token.startsWith("@[" + kind + "#"));
   const english = key => "Translated " + key;
   assert.equal(selectedMentions(token, english)[0].label, "Translated mention." + kind + " #" + (i+1) + " · Keep user name");
   assert.equal(selectedMentions("@[" + legacy[i] + "#" + (i+1) + "]", english)[0].label, "Translated mention." + kind + " #" + (i+1));
 }
});
test("English display names and old aliases select the same categories", () => {
 for(const [query,kind] of [["Endpoint GET /api","endpoint"],["api GET /api","endpoint"],["Application Example","app"],["Root domain example.com","root_domain"],["root_domain example.com","root_domain"]]) {
   const result=mentionSearch(query); assert.equal(result.kind,kind); assert.notEqual(result.query,query);
 }
 assert.equal(mentionSearch("application").kind,"app");
 assert.equal(mentionSearch("root d").categories[0].kind,"root_domain");
 assert.equal(selectedMentions("@[unknown#2]").length,0);
});
