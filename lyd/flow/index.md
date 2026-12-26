<!--
language: en
description: "How Lýd organizes conversations, tasks and projects as flows, and how people choose their level of participation."
lyd_chapter: flow
-->
# Flow

> Anything that happens in an organization over time, such as a project, a conversation or a task.

In our daily lives we're surrounded by conversations. Discussions. Debates. You name it.

Any of these can be a flow. A flow can last a few minutes or continue indefinitely.

A flow has:

* **Original message:** the message that starts the flow. It has a subject (also called a title).
* **Nexus:** each flow belongs to one or more nexus.
* **Messages:** the discussion itself. Each message belongs to just one flow.
* **Type:** determines which features are available, such as voting, editing, history or taking turns in a discussion. Each flow has one type, which can combine several other types.
* **Parent flow:** the flow this one came from. A standalone flow doesn't need a parent.
* **Related flows:** other flows that interact with this one. These links help members trace merges.

## Horizontality

The settings of the nexus determine what members can do with a flow. All members have equal rights.

Every flow must let members reply to the original message.

To preserve as much context and structure as possible, anyone can take the following actions unless the rules say otherwise:

* **Fork:** start a new flow from a particular message. The new flow can have a different type. The message where the fork began links to the new flow, which lists the source flow as its parent.
* **Merge:** combine two flows into a new one with a single set of messages and, optionally, a new opening message.
* **Relate:** link the flow to another flow.
* **Mute:** stop seeing the flow and receiving notifications about it. This affects only the member who mutes it.

These actions keep debates organized and stop side discussions from taking over the main conversation. They also help members manage duplication and information overload.

## Transparency, accessibility and privacy

The settings of the nexus a flow belongs to determine its transparency and privacy.

Every flow and every message in it must have a permalink.

## Cooperation

To make it easier to work together and discuss ideas, members need a simple way to express common responses such as agreement or disagreement. For example, each message could have +1 and −1 buttons.

Flows can also bring in outside feedback: requests, criticism, press inquiries, social media searches and mentions, leaks, ideas and more.

A REST API is required for third-party integrations. For example, [Huginn](https://github.com/huginn/huginn) could provide IFTTT-like automation.
