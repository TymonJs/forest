set terminal pngcairo size 800,600 enhanced font 'Verdana,12'
set output 'plot.png'

set title "Average Surviving Trees vs Forest Density"
set xlabel "Density (%)"
set ylabel "Average Surviving Trees"
set grid
set key off

plot "results.plot" using 1:2 with linespoints lt rgb "#228B22" pt 7 lw 2

set output
