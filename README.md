<h4 align="center">🌐<a href="/README.md">English</a> | <a href="/README-RU.md">Русский</a>

<p align="center"> <img style="padding: 10px" align="center" alt="TourneyHelper logo" src="./branding/exports/logo.png" width="200"> </p>
<p align="center"> <img style="padding: 10px" align="center" alt="TourneyHelper label" src="./branding/exports/label.png" width="350"> </p>

<p align="center">
    <b> A universal toolkit for simplifying event/tournament organization </b>
</p>
<p align="center">
    <a href="https://pkg.go.dev/github.com/dreamervulpi/tourney-helper"><img src="https://img.shields.io/badge/Go.dev-reference-007d9c?logo=go&logoColor=white" alt="Go.dev"></a>
    <a href="https://github.com/DreamerVulpi/tourney-helper/releases"><img src="https://img.shields.io/badge/Version-0.8.0-blue" alt="Version project"></a>
    <a href="https://dreamervulpi.github.io/tourney-helper-website/"><img src="https://img.shields.io/badge/Project website-blue" alt="Project website"></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/📄 License-MIT-green?logo=&logoColor=white" alt="License"></a>
    <a href="https://github.com/DreamerVulpi/tourney-helper/issues"><img src="https://img.shields.io/badge/🪲 Report a bug-Issues-red" alt="ReportBug"></a>
</p>
<p align="center">
    <a href="https://new.donatepay.ru/@dreamervulpi"><img src="https://img.shields.io/badge/💸 Donate-DonatePay-darkgreen.svg" alt="DonatePay"></a>
    <a href="https://boosty.to/dreamervulpi"><img src="https://img.shields.io/badge/Subscription-Boosty-orange?logo=boosty" alt="Subscribe"></a>
</p>

## 💡 Features

### Current version ```0.8.0```
* Support for retrieving data from the [start.gg](https://www.start.gg/), [challonge](https://challonge.com/) tournament platform;
* Support for sending messages via [Discord](https://discord.com/), [Telegram](https://web.telegram.org/);
* The simultaneous use of multiple mailing methods;
* Support for retrieving game IDs for the following games: Tekken 8 and Street Fighter 6;
* A help system to make the app easier to use;
* A system of hotkeys that you can customize to your liking;
* The ability to crop images before adding them to a widget;
* A central widget hub for convenient use of widgets on TVs and/or large screens;
* Widgets that work on the same local network;

### 📨 Automated Notification System for Tournament participants
* Support for retrieving data from the [start.gg](https://www.start.gg/), [challonge](https://challonge.com/) tournament platform;
* Support for sending messages via [Discord](https://discord.com/), [Telegram](https://web.telegram.org/);
* Support for retrieving game IDs for the following games: Tekken 8 and Street Fighter 6;
* Supported tournament types: Single (1-on-1);
* Supported tournament formats: Single | Double Elimination (up to one | two losses);
* Notifications are sent once every 5 minutes;
* The matchmaking speed is ```50–60 players per ~1 minute*```, including player search and saving to a local database.
    * *depending on the stability of your device’s connection to the platforms;
* The following metrics are displayed during matchmaking:
    * load with request rates per second/minute for each platform;
    * time (ms) per request;
    * time (ms) remaining until the end of the broadcast cycle, which is calculated in real time and corresponds to actual processing;
* The system determines:
    * who to send notifications to based on data from the tournament bracket and its local database;
    * in which language to send messages to the player (the default is English, but Russian can be selected. Role IDs will be required if your event includes players who speak different languages);
    * which matches are played independently by players and which will be live-streamed—corresponding messages are sent;
* Thanks to the bot, the notification system allows you to retrieve a player's contact information directly from local storage via the messenger using the following command: ```/contact [in-game_nickname] [game_name]```

### 🗃️ Local player database
* Built-in search by in-game nicknames, contact usernames, or region;
* Automatic addition of players to the database from results found by the notification system;
* Ability to manually add players or import them via CSV or JSON files (using a template) into the database or ban list;
* Ability to copy a single player’s contact information in text format with one click to send to someone;
* Full control over data: Create, edit, delete, ban, and unban users;
* Support for your own ranking league with the ability to reset all players’ rankings with a single click;
* Support for a ban list with automatic removal of bans upon expiration;

### 🏆 Bracket widget
* Displays the tournament bracket based on supported integrations;
* Hovering over a player displays their progress path;
* Displaying matches for live broadcasts;
* You can customize the zoom level, type, and display style of the bracket in real time;
* Support for custom themes (a sample file is located in `widgets/bracket/themes/startgg.css`);
* Each generated link operates based on the source data independently of the others (settings apply to all links);

### 🏆 Scoreboard widget
* Displays scores without third-party integrations;
* Option to specify a country, sports team, and/or your own team logo;
* Option to set a custom logo or a pre-made icon for the reset button;
* Option to specify the event name and/or match format;
* Ability to switch sides or reset to default settings;
* Ability to scale, adjust the spacing between tiles, and change their length;
* Ability to manually adjust the score display to match your design (font, font size, and score digits);
* Support for customizing built-in tiles via CSS and using custom tiles as images with automatic text layout;
* Support for third-party themes (a sample file is located in `widgets/scoreboard/themes/startgg.css`);
* A single link for using the widget;
* Ability to sync with the electronic queue widget;

### 📋 Queue Widget
* 5 modes for different scenarios:
    * Online:
        * Ability to specify match ID, match format, match, results, and status;
    * Offline:
        * Ability to specify match ID, table ID, match format, match, results, and status;
    * Duels:
        * Ability to specify match format, match details, edit match progression, status, and reorder participants;
        * Point system for match wins;
        * Ability to summarize results and save them as text files;
    * Lobby:
        * Same functionality as the standard lobby;
        * Ability to set a player’s status to AFK;
        * Point system for match wins, winning streaks, and rounds;
    * Challenge:
        * Ability to specify participants and track progress in completing challenges;
        * Ability to specify up to 5 challenges for the mode;
        * Point system for completing each challenge;
        * Ability to summarize results and display and save them as text files;
* Audio notifications when new participants or pairs are added;
* Integration with the "Player Database" to add players in any mode;
* Ability to import a text file in "Lobby" and "Trial" modes;

### 👥 Profile and Integration System
* Ability to create, duplicate, export, and import pre-configured settings for all widgets and tools, including authentication;
* The ability to import/export widget content;
* When selecting an OAuth client, only available integrations are displayed to avoid overloading the API;
* Each profile offers 5 slots for each integration, ensuring flexibility and ease of use;
* When one of the widgets or tools is launched, the system blocks access to the profile to prevent accidental data corruption;

## 🚀 Getting Started
1. Download the archive of the latest version from the "Releases" tab.
2. Extract it to a convenient folder.
3. Run ```TourneyHelper.exe```
<p>
   The necessary instructions and tips are available within the program itself when you click the "Help" button.
</p>

## 🗺️ Roadmap

Project Plans and Details [on the website.](https://dreamervulpi.github.io/tourney-helper-website/)

## 📄 License

This project is licensed under the [MIT](./LICENSE) License.

© 2026 DreamerVulpi