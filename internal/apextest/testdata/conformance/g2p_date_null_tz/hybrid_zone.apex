List<Datetime> instants = new List<Datetime>{
    Datetime.newInstanceGmt(1500, 7, 1, 12, 0, 0),
    Datetime.newInstanceGmt(1582, 10, 4, 23, 59, 59),
    Datetime.newInstanceGmt(1582, 10, 15, 0, 0, 0)
};
List<String> parts = new List<String>();
for (Datetime stamp : instants) {
    parts.add(stamp.format('yyyy-MM-dd HH:mm:ss Z z zzzz', zone));
}
String observed = String.join(parts, '|');
