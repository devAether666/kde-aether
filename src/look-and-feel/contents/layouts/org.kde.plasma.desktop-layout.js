var plasma = getApiVersion(1);

var layout = {
    desktops: [{
        applets: [],
        wallpaper: "org.kde.image"
    }],
    panels: [{
        location: "bottom",
        height: 60,
        floating: true,
        alignment: "center",
        lengthMode: "fit",
        applets: [
            { plugin: "org.kde.plasma.kickoff" },
            { plugin: "org.kde.plasma.icontasks" },
            { plugin: "org.kde.plasma.marginsseparator" },
            { plugin: "org.kde.plasma.systemtray" },
            { plugin: "org.kde.plasma.digitalclock" }
        ]
    }]
};

plasma.loadSerializedLayout(layout);
