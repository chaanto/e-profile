import { expect, type Page } from '@playwright/test';
import { test } from './stack.ts';

const TEXT = 'Could we talk about a project?';

async function openContact(page: Page) {
  await page.goto('/');
  await page.locator('#contact').scrollIntoViewIfNeeded();
}

async function fillForm(page: Page, email = 'aiko@example.com') {
  await page.getByLabel('Name', { exact: true }).fill('Aiko Tanaka');
  await page.getByLabel('Email', { exact: true }).fill(email);
  await page.getByLabel('Message', { exact: true }).fill(TEXT);
}

const send = (page: Page) => page.getByRole('button', { name: 'Send message' }).click();

test('a sent message is saved and thanked for', async ({ page, stack }) => {
  // Given three messages this month
  stack.messagesArrived(3);
  await openContact(page);

  // When a guest sends a message
  await fillForm(page);
  await send(page);

  // Then the guest is thanked, and the inbox holds four
  await expect(page.getByText("Thank you. I'll reply within a week.")).toBeVisible();
  expect(stack.savedMessages()).toBe(4);
});

test('a message that did not send keeps its text and sends once on Try again', async ({ page, stack }) => {
  // Given a guest whose message failed while the backend was stopped
  await openContact(page);
  await fillForm(page);
  await stack.plaguin.stop();
  await send(page);
  await expect(page.getByText("Your message didn't send. Your text is still here.")).toBeVisible();
  await expect(page.getByLabel('Message', { exact: true })).toHaveValue(TEXT);
  await stack.plaguin.start();

  // When the guest tries again
  await page.getByRole('button', { name: 'Try again' }).click();

  // Then the guest is thanked, and one message is saved
  await expect(page.getByText("Thank you. I'll reply within a week.")).toBeVisible();
  expect(stack.savedMessages()).toBe(1);
});

test('six messages this month show the filling notice above the form', async ({ page, stack }) => {
  // Given six messages
  stack.messagesArrived(6);

  // When a guest opens Contact
  await openContact(page);

  // Then the notice and the form both show
  await expect(page.getByText('My inbox is filling up this month. I take 10 messages a month.')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Send message' })).toBeVisible();
});

test('ten messages this month close the form until the 1st', async ({ page, stack }) => {
  // Given ten messages
  stack.messagesArrived(10);

  // When a guest opens Contact
  await openContact(page);

  // Then the full notice names the 1st of a month, and no form shows
  await expect(page.getByText('My inbox is full this month')).toBeVisible();
  await expect(page.getByText(/It opens again on 1 [A-Z][a-z]+\./)).toBeVisible();
  await expect(page.getByRole('button', { name: 'Send message' })).toBeHidden();
});

test('a guest who opened the form before the inbox filled up is told it is full', async ({ page, stack }) => {
  // Given a filled form, and an inbox that has filled up since
  await openContact(page);
  await fillForm(page);
  stack.messagesArrived(10);

  // When the guest sends
  await send(page);

  // Then the full notice names the day it reopens, and no 11th message is saved
  await expect(page.getByText(/It opens again on 1 [A-Z][a-z]+\./)).toBeVisible();
  expect(stack.savedMessages()).toBe(10);
});

test('a guest stopped by the hourly limit can send again once it lifts', async ({ page, stack }) => {
  // Given five messages from this network within the hour, and a sixth that was refused
  await openContact(page);
  for (let i = 1; i <= 5; i++) {
    await fillForm(page, `guest${i}@example.com`);
    await send(page);
    await page.getByRole('button', { name: 'Send another message' }).click();
  }
  await fillForm(page);
  await send(page);
  await expect(page.getByText('Too many messages. Try again later.')).toBeVisible();
  expect(stack.savedMessages()).toBe(5);

  // When the hour has passed and the guest sends the same text again
  stack.messagesAged();
  await send(page);

  // Then the message is saved
  await expect(page.getByText("Thank you. I'll reply within a week.")).toBeVisible();
  expect(stack.savedMessages()).toBe(6);
});
