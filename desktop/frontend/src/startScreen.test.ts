import { test } from "node:test";
import assert from "node:assert/strict";
import { chooseStart, liveSetting } from "./startScreen.ts";

test("nothing connected opens Connect with live off", () => {
    assert.deepEqual(chooseStart(false, null), { screen: "connect", live: false });
    assert.deepEqual(chooseStart(false, "on"), { screen: "connect", live: false });
});

test("connected opens live inventory by default", () => {
    assert.deepEqual(chooseStart(true, null), { screen: "inventory", live: true });
    assert.deepEqual(chooseStart(true, "on"), { screen: "inventory", live: true });
});

test("a remembered off setting is kept", () => {
    assert.deepEqual(chooseStart(true, "off"), { screen: "inventory", live: false });
    assert.equal(liveSetting(false), "off");
    assert.equal(liveSetting(true), "on");
});
