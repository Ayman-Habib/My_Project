pub fn parse_into_boxed(s: String) -> Vec<Box<u32>> {
    s.split_whitespace()
        .map(|number| {
            let value = if let Some(thousands) = number.strip_suffix('k') {
                thousands.parse::<f32>().unwrap() * 1000.0
            } else {
                number.parse::<f32>().unwrap()
            };

            Box::new(value as u32)
        })
        .collect()
}

pub fn into_unboxed(a: Vec<Box<u32>>) -> Vec<u32> {
    a.into_iter().map(|number| *number).collect()
}
