import { Config } from "@remotion/cli/config";

Config.setVideoImageFormat("png");
Config.setOverwriteOutput(true);
// Logos render fast; keep the chrome budget tight so render scales linearly with frame count.
Config.setConcurrency(2);
