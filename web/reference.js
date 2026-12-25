// Band, CW, FT8, JS8, SSB. US customary frequencies in MHz.
export const frequencies = [
  ["160 m", "1.810", "1.840", "1.842", "1.910"], ["80 m", "3.560", "3.573", "3.578", "3.985"], ["60 m", "", "5.357", "", "See below"],
  ["40 m", "7.030", "7.074", "7.078", "7.285"], ["30 m", "10.106", "10.136", "10.130", "No phone"], ["20 m", "14.060", "14.074", "14.078", "14.285"],
  ["17 m", "18.096", "18.100", "18.104", "18.130"], ["15 m", "21.060", "21.074", "21.078", "21.385"], ["12 m", "24.906", "24.915", "24.922", "24.950"],
  ["10 m", "28.060", "28.074", "28.078", "28.385"], ["6 m", "50.060", "50.313", "50.318", "50.125 calling"],
];
export const phone = [
  ["160 m", "1.800 to 2.000", ""], ["80 m", "3.800 to 4.000", ""], ["60 m", "5.3515 to 5.3665", "9.15 W ERP, 2.8 kHz wide"], ["60 m channels", "5.332, 5.348, 5.373, 5.405", "Channel centers, 100 W ERP. Dial 1.5 kHz lower on USB."],
  ["40 m", "7.175 to 7.300", ""], ["20 m", "14.225 to 14.350", ""], ["17 m", "18.110 to 18.168", ""], ["15 m", "21.275 to 21.450", ""],
  ["12 m", "24.930 to 24.990", ""], ["10 m", "28.300 to 29.700", "Technician: SSB 28.300 to 28.500, 200 W"],
];
export const weatherRadio = ["162.400", "162.425", "162.450", "162.475", "162.500", "162.525", "162.550"];
export const timeStations = "WWV and WWVH on 2.5, 5, 10 and 15 MHz, and WWV on 20 MHz. The tone at the start of each minute sets a watch or PC clock by ear.";
export const bandGuide = [
  ["160 m and 80 m", "Local, short range", "Regional, up to about 1,000 miles"], ["60 m and 40 m", "Regional, up to about 500 miles. Best daytime choice for in-state traffic with a low antenna.", "Long distance"],
  ["30 m", "Regional and beyond", "Long distance, may fade late"], ["20 m", "Long distance. The usual first choice for POTA and SOTA.", "Often closes after dark when the sun is quiet"],
  ["17 m and 15 m", "Long distance when solar flux is up", "Usually closed"], ["12 m and 10 m", "Long distance when solar flux is high", "Closed, except nearby stations"], ["2 m and 70 cm", "Line of sight. Height matters most.", "Line of sight"],
];
